package logic

import (
	"context"

	"beaver/app/message/message_api/internal/svc"
	"beaver/app/message/message_api/internal/types"
	message_models "beaver/app/message/message_models/chat"

	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type RemoveMessageReactionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 移除消息表情回应
func NewRemoveMessageReactionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RemoveMessageReactionLogic {
	return &RemoveMessageReactionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("remove_message_reaction", ctx),
	}
}

func (l *RemoveMessageReactionLogic) RemoveMessageReaction(req *types.RemoveMessageReactionReq) (resp *types.RemoveMessageReactionRes, err error) {
	if err := checkEmojiID(req.EmojiID); err != nil {
		return nil, err
	}

	// 目标消息必须存在（撤回的消息也允许清理自己的回应记录）
	msg, err := loadReactionTarget(l.svcCtx, req.MessageID)
	if err != nil {
		return nil, err
	}

	// 操作者必须是会话成员
	if err := checkReactionMembership(l.ctx, l.svcCtx, msg.ConversationID, req.UserID); err != nil {
		return nil, err
	}

	// 幂等：记录不存在视为移除成功，且不重复广播
	result := l.svcCtx.DB.Where("message_id = ? AND user_id = ? AND emoji_id = ?", req.MessageID, req.UserID, req.EmojiID).
		Delete(&message_models.ChatMessageReaction{})
	if result.Error != nil {
		l.logger.Error(model.LogMsg{
			Text: "删除表情回应失败",
			Data: map[string]interface{}{"messageId": req.MessageID, "userId": req.UserID, "err": result.Error.Error()},
		})
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return &types.RemoveMessageReactionRes{}, nil
	}

	// 异步广播增量事件（不占 seq、不产生未读）
	go pushReactionEvent(l.logger, msg.ConversationID, req.UserID, req.MessageID, req.EmojiID, "remove", listConversationMembers(l.ctx, l.svcCtx, msg.ConversationID))

	l.logger.Info(model.LogMsg{
		Text: "移除表情回应成功",
		Data: map[string]interface{}{
			"messageId":      req.MessageID,
			"conversationId": msg.ConversationID,
			"userId":         req.UserID,
			"emojiID":       req.EmojiID,
		},
	})
	return &types.RemoveMessageReactionRes{}, nil
}
