/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 Apache-2.0 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the Apache License, Version 2.0.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package messagelogic

import (
	"context"
	"errors"

	message_models "beaver/app/message/message_models/chat"
	chat_rpc "beaver/app/message/message_rpc/pb"
	"beaver/common/models/ctype"
	"beaver/common/wsEnum/wsCommandConst"
	"beaver/common/wsEnum/wsTypeConst"
	pushcli "beaver/remote/push"
	"beaver/utils/beaverlog/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// patchCallAnchor 通话状态补丁：原地更新锚点消息的 status/duration/callMode，不占 seq、不产生未读、不动会话版本。
// 入口条件：Msg.Type=CallMsgType 且 TargetMsgID 非空；其他消息类型携带 TargetMsgID 一律拒绝。
func (l *SendMsgLogic) patchCallAnchor(in *chat_rpc.SendMsgReq) (*chat_rpc.SendMsgRes, error) {
	patch := in.Msg.GetCallMsg()
	if patch == nil || patch.Status < ctype.CallStatusEnded || patch.Status > ctype.CallStatusCanceled {
		return nil, errors.New("无效的通话状态补丁")
	}
	if patch.CallMode != 1 && patch.CallMode != 2 {
		return nil, errors.New("无效的通话模式")
	}

	var anchor message_models.ChatMessage
	var updated bool
	err := l.svcCtx.DB.Transaction(func(tx *gorm.DB) error {
		// 行锁保证同一锚点的并发补丁串行，避免双写与重复广播。
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("message_id = ? AND conversation_id = ? AND msg_type = ?",
				in.Msg.TargetMsgId, in.ConversationId, ctype.CallMsgType).
			First(&anchor).Error; err != nil {
			return errors.New("通话锚点消息不存在")
		}
		if anchor.Msg == nil || anchor.Msg.CallMsg == nil || anchor.Msg.CallMsg.RoomID != patch.RoomId {
			return errors.New("通话锚点消息不匹配")
		}
		if anchor.SendUserID == nil || *anchor.SendUserID != in.UserId {
			return errors.New("无权更新该通话锚点")
		}
		// 终态幂等：重复补丁直接返回当前锚点，绝不回退/覆盖终态。
		if anchor.Msg.CallMsg.Status >= ctype.CallStatusEnded {
			return nil
		}

		anchor.Msg.CallMsg.Status = int(patch.Status)
		anchor.Msg.CallMsg.Duration = patch.Duration
		anchor.Msg.CallMsg.CallMode = int(patch.CallMode)
		anchor.MsgPreview = anchor.PreviewText()
		if err := tx.Model(&message_models.ChatMessage{}).
			Where("id = ?", anchor.ID).
			Updates(map[string]interface{}{
				"msg":         anchor.Msg,
				"msg_preview": anchor.MsgPreview,
			}).Error; err != nil {
			return err
		}
		updated = true
		return nil
	})
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "更新通话锚点消息失败", Data: map[string]interface{}{
			"messageId": in.Msg.TargetMsgId, "roomId": patch.RoomId, "err": err.Error(),
		}})
		return nil, err
	}

	if updated {
		go l.pushCallAnchorEvent(&anchor)
		l.logger.Info(model.LogMsg{Text: "通话锚点消息已更新", Data: map[string]interface{}{
			"messageId": anchor.MessageID, "roomId": anchor.Msg.CallMsg.RoomID, "status": anchor.Msg.CallMsg.Status,
		}})
	}
	return l.callAnchorRes(&anchor)
}

// callAnchorRes 以锚点消息自身构造响应（seq/id 均为原锚点，不是新消息）。
func (l *SendMsgLogic) callAnchorRes(anchor *message_models.ChatMessage) (*chat_rpc.SendMsgRes, error) {
	converted, err := l.convertCtypeMsgToGrpcMsg(*anchor.Msg)
	if err != nil {
		return nil, err
	}
	sender, err := l.getSenderInfo(*anchor)
	if err != nil {
		return nil, err
	}
	return &chat_rpc.SendMsgRes{
		Id:               uint32(anchor.ID),
		MessageId:        anchor.MessageID,
		ConversationId:   anchor.ConversationID,
		Msg:              converted,
		Sender:           sender,
		CreatedAt:        anchor.CreatedAt.String(),
		MsgPreview:       anchor.MsgPreview,
		Status:           uint32(anchor.Status),
		Seq:              anchor.Seq,
		ConversationType: uint32(anchor.ConversationType),
	}, nil
}

// pushCallAnchorEvent 向会话全体成员广播锚点状态增量事件（不占 seq、不产生未读）。
func (l *SendMsgLogic) pushCallAnchorEvent(anchor *message_models.ChatMessage) {
	defer func() {
		if r := recover(); r != nil {
			l.logger.Error(model.LogMsg{Text: "推送通话锚点状态事件时发生panic", Data: map[string]interface{}{
				"messageId": anchor.MessageID, "panic": r,
			}})
		}
	}()

	var rows []message_models.ChatUserConversation
	if err := l.svcCtx.DB.Where("conversation_id = ?", anchor.ConversationID).Find(&rows).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "查询通话锚点广播成员失败", Data: map[string]interface{}{
			"messageId": anchor.MessageID, "err": err.Error(),
		}})
		return
	}
	for _, row := range rows {
		payload := map[string]interface{}{
			"command":        wsCommandConst.CHAT_MESSAGE,
			"type":           wsTypeConst.ChatMessageCallStatusReceive,
			"senderId":       "",
			"targetId":       row.UserID,
			"conversationId": anchor.ConversationID,
			"body": map[string]interface{}{
				"messageId":  anchor.MessageID,
				"roomId":     anchor.Msg.CallMsg.RoomID,
				"status":     anchor.Msg.CallMsg.Status,
				"duration":   anchor.Msg.CallMsg.Duration,
				"callMode":   anchor.Msg.CallMsg.CallMode,
				"msgPreview": anchor.MsgPreview,
			},
		}
		if err := pushcli.SendRealtimeApi(context.Background(), "chat", payload); err != nil {
			l.logger.Error(model.LogMsg{Text: "推送通话锚点状态事件失败", Data: map[string]interface{}{
				"messageId": anchor.MessageID, "memberId": row.UserID, "err": err.Error(),
			}})
		}
	}
}
