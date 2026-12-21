package logic

import (
	"context"
	"errors"

	"beaver/app/message/message_api/internal/svc"
	"beaver/app/message/message_api/internal/types"
	message_models "beaver/app/message/message_models/chat"

	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"gorm.io/gorm"
)

type AddMessageReactionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 添加消息表情回应
func NewAddMessageReactionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddMessageReactionLogic {
	return &AddMessageReactionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("add_message_reaction", ctx),
	}
}

func (l *AddMessageReactionLogic) AddMessageReaction(req *types.AddMessageReactionReq) (resp *types.AddMessageReactionRes, err error) {
	if err := checkEmojiID(req.EmojiID); err != nil {
		return nil, err
	}

	// 目标消息校验：必须存在，已撤回的消息禁止新增回应（对标飞书校验）
	msg, err := loadReactionTarget(l.svcCtx, req.MessageID)
	if err != nil {
		return nil, err
	}
	if msg.Status == 2 {
		return nil, errors.New("消息已撤回，无法回应")
	}

	// 操作者必须是会话成员
	if err := checkReactionMembership(l.ctx, l.svcCtx, msg.ConversationID, req.UserID); err != nil {
		return nil, err
	}

	// 幂等：一人一表情唯一，重复添加直接成功且不重复广播
	var existing message_models.ChatMessageReaction
	err = l.svcCtx.DB.Where("message_id = ? AND user_id = ? AND emoji_id = ?", req.MessageID, req.UserID, req.EmojiID).
		First(&existing).Error
	if err == nil {
		return &types.AddMessageReactionRes{}, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		l.logger.Error(model.LogMsg{
			Text: "查询表情回应失败",
			Data: map[string]interface{}{"messageId": req.MessageID, "userId": req.UserID, "err": err.Error()},
		})
		return nil, err
	}

	record := message_models.ChatMessageReaction{
		MessageID:      req.MessageID,
		ConversationID: msg.ConversationID,
		UserID:         req.UserID,
		EmojiID:       req.EmojiID,
	}
	if err := l.svcCtx.DB.Create(&record).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "记录表情回应失败",
			Data: map[string]interface{}{"messageId": req.MessageID, "userId": req.UserID, "err": err.Error()},
		})
		return nil, errors.New("回应失败")
	}

	// 异步广播增量事件（不占 seq、不产生未读）
	go pushReactionEvent(l.logger, msg.ConversationID, req.UserID, req.MessageID, req.EmojiID, "add", listConversationMembers(l.ctx, l.svcCtx, msg.ConversationID))

	l.logger.Info(model.LogMsg{
		Text: "添加表情回应成功",
		Data: map[string]interface{}{
			"messageId":      req.MessageID,
			"conversationId": msg.ConversationID,
			"userId":         req.UserID,
			"emojiID":       req.EmojiID,
		},
	})
	return &types.AddMessageReactionRes{}, nil
}
