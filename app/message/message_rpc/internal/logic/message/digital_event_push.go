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
	"fmt"
	"strings"
	"time"

	accttypes "beaver/app/account/account_rpc/pb"
	message_models "beaver/app/message/message_models/chat"
	"beaver/app/message/message_rpc/internal/svc"
	chat_rpc "beaver/app/message/message_rpc/pb"
	"beaver/common/const/chattypeconst"
	"beaver/common/const/mqwsconst"
	"beaver/common/models/ctype"
	"beaver/openevent"
	"beaver/remote/open"
	opentype "beaver/types/remote/open"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/conversation"
)

type digitalEventPusher struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func newDigitalEventPusher(ctx context.Context, svcCtx *svc.ServiceContext) *digitalEventPusher {
	return &digitalEventPusher{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("digital_event_push", ctx)}
}

func (p *digitalEventPusher) tryPush(in *chat_rpc.SendMsgReq, msg *ctype.Msg) {
	defer func() {
		if r := recover(); r != nil {
			p.logger.Error(model.LogMsg{Text: "数字伙伴事件推送panic", Data: map[string]any{"err": fmt.Sprintf("%v", r)}})
		}
	}()

	// 数字伙伴自己的回复不再投回去，避免群里来回叫醒。
	if isOpenDigitalSender(in.DeviceId) {
		return
	}

	// 会话类型以会话元数据为准，不从会话ID前缀推断
	conversationType, err := message_models.LoadConversationType(p.svcCtx.DB, in.ConversationId)
	if err != nil {
		p.logger.Warn(model.LogMsg{Text: "查询会话类型失败，跳过数字伙伴事件推送", Data: map[string]any{"conversationId": in.ConversationId, "err": err.Error()}})
		return
	}
	userIDs := conversation.ParseConversationIDs(conversationType, in.ConversationId)

	switch {
	case chattypeconst.IsP2P(conversationType):
		eventBody := p.buildEventBody(in, msg, openevent.EventIMMessageReceive, "p2p")
		p.pushPrivateChat(in.UserId, userIDs, eventBody)
	case conversationType == chattypeconst.Group:
		eventBody := p.buildEventBody(in, msg, openevent.EventIMMessageReceiveGroup, "group")
		p.pushGroupAt(in.UserId, in.ConversationId, msg, eventBody)
	}
}

func (p *digitalEventPusher) pushPrivateChat(senderID string, userIDs []string, event map[string]interface{}) {
	if len(userIDs) != 2 {
		return
	}
	var peerID string
	for _, uid := range userIDs {
		if uid != senderID {
			peerID = uid
			break
		}
	}
	if peerID == "" {
		return
	}

	res, err := open.GetDigitalByUserIDApi(p.ctx, nil, &opentype.GetDigitalByUserIDReq{DigitalUserId: peerID})
	if err != nil || res == nil || !res.Found {
		return
	}

	// builtin 模式：投 agent_task，由 beaver-agent 消费跑 LLM。
	if res.Runtime == "builtin" {
		p.pushAgentTask(res.DigitalId, event)
		return
	}

	// workflow 模式：投 workflow_task，由 workflow 引擎消费（按 Nodes/Edges 调度）。
	if res.Runtime == "workflow" {
		p.pushWorkflowTask(res.DigitalId, event)
		return
	}

	// external 模式：走 openevent → WS 长连接下发外部 agent。
	p.dispatch(res.DigitalId, openevent.EventIMMessageReceive, event)
}

func (p *digitalEventPusher) pushGroupAt(senderID, conversationID string, msg *ctype.Msg, event map[string]interface{}) {
	if msg == nil || len(msg.AtUserIDs) == 0 {
		return
	}

	for _, atUserID := range msg.AtUserIDs {
		res, err := open.GetDigitalByUserIDApi(p.ctx, nil, &opentype.GetDigitalByUserIDReq{DigitalUserId: atUserID})
		if err != nil || res == nil || !res.Found {
			continue
		}
		// builtin 模式：投 agent_task。
		if res.Runtime == "builtin" {
			p.pushAgentTask(res.DigitalId, event)
			continue
		}
		// workflow 模式：投 workflow_task。
		if res.Runtime == "workflow" {
			p.pushWorkflowTask(res.DigitalId, event)
			continue
		}
		// external 模式：走 openevent。
		p.dispatch(res.DigitalId, openevent.EventIMMessageReceiveGroup, event)
	}
}

// dispatch external 模式：走 openevent → WS 长连接下发外部 agent。
func (p *digitalEventPusher) dispatch(digitalID, eventType string, event map[string]interface{}) {
	conversationID, _ := event["conversation_id"].(string)
	if err := openevent.Push(p.ctx, digitalID, eventType, conversationID, event); err != nil {
		p.logger.Error(model.LogMsg{
			Text: "数字伙伴事件投递失败",
			Data: map[string]any{"digitalId": digitalID, "event": eventType, "err": err.Error()},
		})
	}
}

// pushAgentTask builtin 模式：投 agent_task topic，由 beaver-agent 消费跑 LLM。
// 消息体对齐 agent consumer.py 的 payload 结构：digitalId + userId + conversationId + content + messageId。
func (p *digitalEventPusher) pushAgentTask(digitalID string, event map[string]interface{}) {
	message, _ := event["message"].(map[string]interface{})
	payload := map[string]interface{}{
		"messageId":      message["message_id"],
		"userId":         event["sender_id"],
		"conversationId": event["conversation_id"],
		"content":        message["content"],
		"digitalId":      digitalID,
	}
	envelope := map[string]interface{}{"payload": payload}
	if err := p.svcCtx.RocketMQ.SendMessage(p.ctx, mqwsconst.TopicAgentTask, envelope); err != nil {
		p.logger.Error(model.LogMsg{Text: "agent_task 投递失败", Data: map[string]any{"digitalId": digitalID, "messageId": message["message_id"], "err": err.Error()}})
	}
}

// pushWorkflowTask workflow 模式：投 workflow_task topic，由 workflow 引擎消费（按 Nodes/Edges 调度）。
func (p *digitalEventPusher) pushWorkflowTask(digitalID string, event map[string]interface{}) {
	message, _ := event["message"].(map[string]interface{})
	payload := map[string]interface{}{
		"messageId":      message["message_id"],
		"userId":         event["sender_id"],
		"conversationId": event["conversation_id"],
		"content":        message["content"],
		"digitalId":      digitalID,
	}
	envelope := map[string]interface{}{"payload": payload}
	if err := p.svcCtx.RocketMQ.SendMessage(p.ctx, mqwsconst.TopicWorkflowTask, envelope); err != nil {
		p.logger.Error(model.LogMsg{Text: "workflow_task 投递失败", Data: map[string]any{"digitalId": digitalID, "messageId": message["message_id"], "err": err.Error()}})
	}
}

// buildEventBody 构造对标飞书/钉钉的标准事件信封。
//
// 顶层保留 sender_id / conversation_id / event_type 便于各模式复用与路由；
// 业务正文收敛到 sender + message 两个对象，外部 agent 按同一套契约解析：
//
//	{
//	  "event_id": "<message_id>",         // 幂等键
//	  "event_type": "im.message.receive",
//	  "create_time": 1700000000000,
//	  "sender_id": "...", "conversation_id": "...",
//	  "sender": {"sender_id": "...", "sender_name": "张三", "sender_type": "user"},
//	  "message": {
//	    "message_id": "...", "chat_id": "...", "chat_type": "p2p|group",
//	    "msg_type": "text|markdown|image|file|audio|video|...",
//	    "content": "...",                 // 文本正文；非文本为可读占位
//	    "resource": {"url": "...", ...}, // 非文本资源（仅非文本时有）
//	    "mentions": [], "reply_to": ""
//	  }
//	}
func (p *digitalEventPusher) buildEventBody(in *chat_rpc.SendMsgReq, msg *ctype.Msg, eventType, chatType string) map[string]interface{} {
	content, resource := extractMessageContent(msg)
	mentions := msg.AtUserIDs
	if mentions == nil {
		mentions = []string{}
	}
	replyTo := ""
	if msg != nil && msg.Reply != nil {
		replyTo = msg.Reply.OriginMsgID
	}
	return map[string]interface{}{
		"event_id":        in.MessageId,
		"event_type":      eventType,
		"create_time":     time.Now().UnixMilli(),
		"sender_id":       in.UserId,
		"conversation_id": in.ConversationId,
		"sender": map[string]interface{}{
			"sender_id":   in.UserId,
			"sender_name": p.resolveSenderName(in.UserId),
			"sender_type": "user",
		},
		"message": map[string]interface{}{
			"message_id": in.MessageId,
			"chat_id":    in.ConversationId,
			"chat_type":  chatType,
			"msg_type":   msgTypeName(msg),
			"content":    content,
			"resource":   resource,
			"mentions":   mentions,
			"reply_to":   replyTo,
		},
	}
}

// resolveSenderName 查发送者昵称，失败不阻塞主流程。
func (p *digitalEventPusher) resolveSenderName(userID string) string {
	if userID == "" {
		return ""
	}
	resp, err := p.svcCtx.UserRpc.UserInfo(p.ctx, &accttypes.UserInfoReq{UserID: userID})
	if err != nil || resp == nil || resp.UserInfo == nil || resp.UserInfo.NickName == "" {
		return userID
	}
	return resp.UserInfo.NickName
}

// extractMessageContent 返回可读正文与非文本资源对象。
// 文本类消息 resource 为 nil；非文本类 content 为占位说明，结构化字段放 resource。
func extractMessageContent(msg *ctype.Msg) (string, map[string]interface{}) {
	if msg == nil {
		return "", nil
	}
	switch msg.Type {
	case ctype.TextMsgType:
		if msg.TextMsg != nil {
			return msg.TextMsg.Content, nil
		}
	case ctype.MarkdownMsgType:
		if msg.MarkdownMsg != nil {
			return msg.MarkdownMsg.Content, nil
		}
	case ctype.ImageMsgType:
		if msg.ImageMsg != nil {
			return "[图片]", map[string]interface{}{
				"url": msg.ImageMsg.FileUrl, "width": msg.ImageMsg.Width,
				"height": msg.ImageMsg.Height, "size": msg.ImageMsg.Size,
			}
		}
	case ctype.VideoMsgType:
		if msg.VideoMsg != nil {
			return "[视频]", map[string]interface{}{
				"url": msg.VideoMsg.FileUrl, "width": msg.VideoMsg.Width,
				"height": msg.VideoMsg.Height, "duration": msg.VideoMsg.Duration,
				"thumbnail_url": msg.VideoMsg.ThumbnailUrl, "size": msg.VideoMsg.Size,
			}
		}
	case ctype.FileMsgType:
		if msg.FileMsg != nil {
			return "[文件] " + msg.FileMsg.FileName, map[string]interface{}{
				"url": msg.FileMsg.FileUrl, "file_name": msg.FileMsg.FileName,
				"size": msg.FileMsg.Size, "mime_type": msg.FileMsg.MimeType,
				"extension": msg.FileMsg.Extension,
			}
		}
	case ctype.VoiceMsgType:
		if msg.VoiceMsg != nil {
			return "[语音]", map[string]interface{}{
				"url": msg.VoiceMsg.FileUrl, "duration": msg.VoiceMsg.Duration,
				"size": msg.VoiceMsg.Size,
			}
		}
	case ctype.AudioFileMsgType:
		if msg.AudioFileMsg != nil {
			return "[音频] " + msg.AudioFileMsg.FileName, map[string]interface{}{
				"url": msg.AudioFileMsg.FileUrl, "file_name": msg.AudioFileMsg.FileName,
				"duration": msg.AudioFileMsg.Duration, "size": msg.AudioFileMsg.Size,
			}
		}
	case ctype.EmojiMsgType:
		if msg.EmojiMsg != nil {
			return "[表情]", map[string]interface{}{
				"url": msg.EmojiMsg.FileUrl, "emoji_id": msg.EmojiMsg.EmojiID,
				"package_id": msg.EmojiMsg.PackageID,
			}
		}
	case ctype.LinkMsgType:
		if msg.LinkMsg != nil {
			return msg.LinkMsg.Title, map[string]interface{}{
				"url": msg.LinkMsg.URL, "title": msg.LinkMsg.Title,
				"desc": msg.LinkMsg.Desc, "image_url": msg.LinkMsg.ImageURL,
			}
		}
	case ctype.CloudDocMsgType:
		if msg.CloudDocMsg != nil {
			return "[云文档] " + msg.CloudDocMsg.Title, map[string]interface{}{
				"doc_id": msg.CloudDocMsg.DocID, "doc_type": msg.CloudDocMsg.DocType,
				"title": msg.CloudDocMsg.Title,
			}
		}
	case ctype.CardMsgType:
		if msg.CardMsg != nil {
			return "[名片]", map[string]interface{}{
				"card_type": msg.CardMsg.CardType, "id": msg.CardMsg.ID,
			}
		}
	case ctype.ForwardMsgType:
		if msg.ForwardMsg != nil {
			return "[转发] " + msg.ForwardMsg.Title, map[string]interface{}{
				"title": msg.ForwardMsg.Title, "record_id": msg.ForwardMsg.RecordID,
				"count": msg.ForwardMsg.Count,
			}
		}
	case ctype.NotificationMsgType:
		return "[通知]", nil
	case ctype.CallMsgType:
		return "[通话]", nil
	case ctype.WithdrawMsgType:
		return "[撤回]", nil
	}
	return "", nil
}

func msgTypeName(msg *ctype.Msg) string {
	if msg == nil {
		return "text"
	}
	switch msg.Type {
	case ctype.TextMsgType:
		return "text"
	case ctype.MarkdownMsgType:
		return "markdown"
	case ctype.ImageMsgType:
		return "image"
	case ctype.VideoMsgType:
		return "video"
	case ctype.FileMsgType:
		return "file"
	case ctype.VoiceMsgType:
		return "audio"
	case ctype.AudioFileMsgType:
		return "audio_file"
	case ctype.EmojiMsgType:
		return "emoji"
	case ctype.LinkMsgType:
		return "link"
	case ctype.CloudDocMsgType:
		return "cloud_doc"
	case ctype.CardMsgType:
		return "card"
	case ctype.ForwardMsgType:
		return "forward"
	case ctype.NotificationMsgType:
		return "notification"
	case ctype.CallMsgType:
		return "call"
	case ctype.WithdrawMsgType:
		return "withdraw"
	default:
		return "unknown"
	}
}

func isDigitalPeer(ctx context.Context, peerUserID string) bool {
	if peerUserID == "" {
		return false
	}
	res, err := open.GetDigitalByUserIDApi(ctx, nil, &opentype.GetDigitalByUserIDReq{DigitalUserId: peerUserID})
	return err == nil && res != nil && res.Found
}

func isOpenDigitalSender(deviceID string) bool {
	return strings.EqualFold(deviceID, "open_digital")
}
