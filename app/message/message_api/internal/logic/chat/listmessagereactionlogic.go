package logic

import (
	"context"
	"errors"
	"sort"

	"beaver/app/message/message_api/internal/svc"
	"beaver/app/message/message_api/internal/types"
	message_models "beaver/app/message/message_models/chat"

	beaverlog "beaver/utils/beaverlog"
	beaverlogmodel "beaver/utils/beaverlog/model"
)

type ListMessageReactionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 批量查询消息表情回应聚合
func NewListMessageReactionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMessageReactionLogic {
	return &ListMessageReactionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("list_message_reaction", ctx),
	}
}

// latestUserIDsLimit 头像堆叠展示用的最近回应者数量
const latestUserIDsLimit = 3

func (l *ListMessageReactionLogic) ListMessageReaction(req *types.ListMessageReactionReq) (resp *types.ListMessageReactionRes, err error) {
	if len(req.MessageIDs) == 0 || len(req.MessageIDs) > 100 {
		return nil, errors.New("消息ID列表须为 1-100 条")
	}

	// 操作者必须是该会话成员（批量接口按会话校验一次）
	if err := checkReactionMembership(l.ctx, l.svcCtx, req.ConversationID, req.UserID); err != nil {
		return nil, err
	}

	var rows []message_models.ChatMessageReaction
	if err := l.svcCtx.DB.
		Where("conversation_id = ? AND message_id IN ?", req.ConversationID, req.MessageIDs).
		Order("created_at DESC").
		Find(&rows).Error; err != nil {
		l.logger.Error(beaverlogmodel.LogMsg{
			Text: "查询表情回应失败",
			Data: map[string]interface{}{
				"conversationId": req.ConversationID,
				"err":            err.Error(),
			},
		})
		return nil, err
	}

	// 按 message → emojiID 聚合：计数 + 是否包含自己 + 最近回应者
	type emojiAgg struct {
		count     int64
		includesMe bool
		userIDs   []string // created_at DESC，取前 latestUserIDsLimit 个
	}
	byMsg := make(map[string]map[string]*emojiAgg, len(req.MessageIDs))
	for i := range rows {
		row := rows[i]
		aggMap, ok := byMsg[row.MessageID]
		if !ok {
			aggMap = make(map[string]*emojiAgg)
			byMsg[row.MessageID] = aggMap
		}
		agg, ok := aggMap[row.EmojiID]
		if !ok {
			agg = &emojiAgg{}
			aggMap[row.EmojiID] = agg
		}
		agg.count++
		if row.UserID == req.UserID {
			agg.includesMe = true
		}
		if len(agg.userIDs) < latestUserIDsLimit {
			agg.userIDs = append(agg.userIDs, row.UserID)
		}
	}

	list := make([]types.MessageReactionItem, 0, len(req.MessageIDs))
	for _, messageID := range req.MessageIDs {
		item := types.MessageReactionItem{MessageID: messageID, Reactions: []types.ReactionSummary{}}
		if aggMap, ok := byMsg[messageID]; ok {
			emojiIDs := make([]string, 0, len(aggMap))
			for k := range aggMap {
				emojiIDs = append(emojiIDs, k)
			}
			// 稳定输出顺序（按人数多的在前）
			sort.Slice(emojiIDs, func(i, j int) bool {
				return aggMap[emojiIDs[i]].count > aggMap[emojiIDs[j]].count
			})
			for _, k := range emojiIDs {
				agg := aggMap[k]
				item.Reactions = append(item.Reactions, types.ReactionSummary{
					EmojiID:      k,
					Count:         agg.count,
					IncludesMe:    agg.includesMe,
					LatestUserIDs: agg.userIDs,
				})
			}
		}
		list = append(list, item)
	}

	return &types.ListMessageReactionRes{List: list}, nil
}
