package logic

import (
	"context"
	"encoding/json"
	"errors"

	"beaver/app/auth/auth_api/internal/svc"
	"beaver/app/auth/auth_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type ListSessionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 列出用户当前全部会话（设备列表等场景 S2S 调用）
func NewListSessionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListSessionsLogic {
	return &ListSessionsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("ListSessions", ctx),
	}
}

// ListSessions SCAN cur 槽位指针，逐个读 sid 主记录。
// 指针存在但主记录已过期/缺失的视为残留，跳过不报错。
func (l *ListSessionsLogic) ListSessions(req *types.ListSessionsReq) (resp *types.ListSessionsRes, err error) {
	if req.Audience == "" || req.UserID == "" {
		return nil, errors.New("参数不完整")
	}

	sids, err := l.svcCtx.Redis.SMembers(uidKey(req.Audience, req.UserID)).Result()
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "列出会话失败", Data: map[string]any{
			"audience": req.Audience, "userId": req.UserID, "err": err.Error(),
		}})
		return nil, errors.New("列出会话失败")
	}
	sessions := make([]types.SessionInfo, 0, len(sids))
	for _, sid := range sids {
		raw, err := l.svcCtx.Redis.Get(sidKey(req.Audience, sid)).Result()
		if err != nil {
			continue
		}
		var body sessionBody
		if json.Unmarshal([]byte(raw), &body) != nil {
			continue
		}
		sessions = append(sessions, types.SessionInfo{
			Slot:     body.Slot,
			DeviceID: body.DeviceID,
		})
	}
	return &types.ListSessionsRes{Sessions: sessions}, nil
}
