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

package logic

import (
	"context"
	"errors"
	"time"

	"beaver/app/message/message_api/internal/svc"
	"beaver/app/message/message_api/internal/types"
	message_models "beaver/app/message/message_models/chat"
	chat_rpc "beaver/app/message/message_rpc/pb"
	"beaver/common/models/ctype"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"github.com/google/uuid"
)

type RecallMessageLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewRecallMessageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecallMessageLogic {
	return &RecallMessageLogic{
		ctx:    ctx,
		logger: beaverlog.New("recall_msg", ctx),
		svcCtx: svcCtx,
	}
}

func (l *RecallMessageLogic) RecallMessage(req *types.RecallMessageReq) (resp *types.RecallMessageRes, err error) {
	// 1. 获取原始消息
	var msg message_models.ChatMessage
	err = l.svcCtx.DB.Where("message_id = ?", req.MessageID).First(&msg).Error
	if err != nil {
		l.logger.Warn(model.LogMsg{
			Text: "撤回消息不存在",
			Data: map[string]any{
				"userId":    req.UserID,
				"messageId": req.MessageID,
				"err":       err.Error(),
			},
		})
		return nil, errors.New("消息不存在")
	}

	// 2. 权限校验
	if msg.SendUserID == nil || *msg.SendUserID != req.UserID {
		l.logger.Warn(model.LogMsg{
			Text: "无权撤回他人消息",
			Data: map[string]any{
				"userId":         req.UserID,
				"messageId":      req.MessageID,
				"conversationId": msg.ConversationID,
			},
		})
		return nil, errors.New("无权撤回他人消息")
	}
	if msg.MsgType == ctype.CallMsgType {
		return nil, errors.New("通话消息不支持撤回")
	}

	// 3. 时效性校验（对标大厂：3分钟限制）
	if time.Since(time.Time(msg.CreatedAt)) > 3*time.Minute {
		l.logger.Warn(model.LogMsg{
			Text: "撤回已超时",
			Data: map[string]any{
				"userId":         req.UserID,
				"messageId":      req.MessageID,
				"conversationId": msg.ConversationID,
			},
		})
		return nil, errors.New("超过3分钟，无法撤回")
	}

	// 4. 幂等校验：已撤回的消息不能重复撤回
	if msg.Status == 2 {
		l.logger.Warn(model.LogMsg{
			Text: "消息已被撤回",
			Data: map[string]any{
				"userId":         req.UserID,
				"messageId":      req.MessageID,
				"conversationId": msg.ConversationID,
			},
		})
		return nil, errors.New("消息已撤回")
	}

	// 5. 原消息状态翻新：历史/同步/搜索接口对 status=2 只回占位骨架，不下发原文（对标大厂双管齐下：翻状态 + 控制消息广播）
	if err := l.svcCtx.DB.Model(&message_models.ChatMessage{}).
		Where("message_id = ? AND status <> 2", req.MessageID).
		Update("status", 2).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "标记消息已撤回失败",
			Data: map[string]any{
				"userId":         req.UserID,
				"messageId":      req.MessageID,
				"conversationId": msg.ConversationID,
				"err":            err.Error(),
			},
		})
		return nil, errors.New("撤回失败")
	}

	// 6. 产生一条"撤回指令"到同步流（不携带原文快照）
	// 这条指令消息有自己的 Seq，会正常进入同步流，客户端通过 originMsgId 识别被撤回的消息
	_, err = l.svcCtx.ChatRpc.SendMsg(l.ctx, &chat_rpc.SendMsgReq{
		UserId:         req.UserID,
		ConversationId: msg.ConversationID,
		MessageId:      uuid.New().String(), // 指令消息本身的ID
		Msg: &chat_rpc.Msg{
			Type: uint32(ctype.WithdrawMsgType),
			WithdrawMsg: &chat_rpc.WithdrawMsg{
				OriginMsgId: req.MessageID,
			},
		},
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "发送撤回指令失败",
			Data: map[string]any{
				"userId":         req.UserID,
				"messageId":      req.MessageID,
				"conversationId": msg.ConversationID,
				"err":            err.Error(),
			},
		})
		return nil, errors.New("撤回失败")
	}

	l.logger.Info(model.LogMsg{
		Text: "消息撤回成功",
		Data: map[string]any{
			"messageId":      req.MessageID,
			"userId":         req.UserID,
			"conversationId": msg.ConversationID,
		},
	})

	return &types.RecallMessageRes{
		MessageID:  req.MessageID,
		RecallTime: time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}
