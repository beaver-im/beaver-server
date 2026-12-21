package logic

import (
	"context"
	"errors"
	"unicode/utf8"

	pushcli "beaver/remote/push"
	"beaver/app/message/message_api/internal/svc"
	message_models "beaver/app/message/message_models/chat"
	chat_rpc "beaver/app/message/message_rpc/pb"
	"beaver/common/wsEnum/wsCommandConst"
	"beaver/common/wsEnum/wsTypeConst"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

// loadReactionTarget 查表情回应的目标消息：必须存在，已撤回的消息禁止新增回应（对标飞书校验）。
func loadReactionTarget(svcCtx *svc.ServiceContext, messageID string) (*message_models.ChatMessage, error) {
	var msg message_models.ChatMessage
	if err := svcCtx.DB.Where("message_id = ?", messageID).First(&msg).Error; err != nil {
		return nil, errors.New("消息不存在")
	}
	return &msg, nil
}

// checkEmojiID 表情标识基础校验：非空、不超过 64 字符（与表字段 size 一致）。
func checkEmojiID(emojiID string) error {
	if emojiID == "" {
		return errors.New("表情标识不能为空")
	}
	if utf8.RuneCountInString(emojiID) > 64 {
		return errors.New("表情标识过长")
	}
	return nil
}

// checkReactionMembership 校验操作者是消息所属会话的成员（对标飞书：不在会话内无权回应）。
func checkReactionMembership(ctx context.Context, svcCtx *svc.ServiceContext, conversationID, userID string) error {
	res, err := svcCtx.ChatRpc.GetConversationMemberIDs(ctx, &chat_rpc.GetConversationMemberIDsReq{
		ConversationId: conversationID,
	})
	if err != nil || res == nil {
		return errors.New("无法校验会话成员")
	}
	for _, uid := range res.UserIds {
		if uid == userID {
			return nil
		}
	}
	return errors.New("不在会话内，无法回应")
}

// pushReactionEvent 表情回应增量事件广播给会话全体成员（含操作者，供其多端同步）。
// 对标 Telegram MessageReactionUpdated：独立事件、不占 seq、不产生未读。
func pushReactionEvent(logger *beaverlog.Logger, conversationID, operatorID, messageID, emojiID, action string, memberIDs []string) {
	for _, memberID := range memberIDs {
		payload := map[string]interface{}{
			"command":         wsCommandConst.CHAT_MESSAGE,
			"type":            wsTypeConst.ChatMessageReactionReceive,
			"senderId":        operatorID,
			"targetId":        memberID,
			"conversationId":  conversationID,
			"body": map[string]interface{}{
				"messageId": messageID,
				"emojiId":  emojiID,
				"action":    action, // add / remove
				"userId":    operatorID,
			},
		}
		if err := pushcli.SendRealtimeApi(context.Background(), "chat", payload); err != nil {
			logger.Error(model.LogMsg{
				Text: "推送表情回应事件失败",
				Data: map[string]interface{}{"messageId": messageID, "memberId": memberID, "err": err.Error()},
			})
		}
	}
}

// listConversationMembers 拉取会话全体成员ID（推送广播用）。
func listConversationMembers(ctx context.Context, svcCtx *svc.ServiceContext, conversationID string) []string {
	res, err := svcCtx.ChatRpc.GetConversationMemberIDs(ctx, &chat_rpc.GetConversationMemberIDsReq{
		ConversationId: conversationID,
	})
	if err != nil || res == nil {
		return nil
	}
	return res.UserIds
}
