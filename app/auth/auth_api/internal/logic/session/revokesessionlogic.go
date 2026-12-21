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

type RevokeSessionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 作废会话（登出/踢设备/改密 S2S 调用）
func NewRevokeSessionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RevokeSessionLogic {
	return &RevokeSessionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("RevokeSession", ctx),
	}
}

// RevokeSession 作废会话，两种粒度：
//   - deviceId 非空：只作废该设备当前 sid（登出/踢设备）
//   - 仅 userId：作废该用户全部 sid（改密/封号全端下线）
func (l *RevokeSessionLogic) RevokeSession(req *types.RevokeSessionReq) (resp *types.RevokeSessionRes, err error) {
	if req.Audience == "" || req.UserID == "" {
		return nil, errors.New("作废会话参数不完整")
	}

	pipe := l.svcCtx.Redis.Pipeline()
	iter := l.svcCtx.Redis.Scan(0, curKey(req.Audience, req.UserID, "*"), 100).Iterator()
	for iter.Next() {
		curK := iter.Val()
		sid, err := l.svcCtx.Redis.Get(curK).Result()
		if err != nil || sid == "" {
			continue
		}
		if req.DeviceID != "" {
			// 按设备精确作废：会话体 deviceId 不匹配的跳过。
			raw, err := l.svcCtx.Redis.Get(sidKey(req.Audience, sid)).Result()
			if err != nil {
				continue
			}
			var body sessionBody
			if json.Unmarshal([]byte(raw), &body) != nil || body.DeviceID != req.DeviceID {
				continue
			}
		}
		pipe.Del(sidKey(req.Audience, sid), curK)
	}
	if err = iter.Err(); err != nil {
		l.logger.Error(model.LogMsg{Text: "作废会话失败", Data: map[string]any{
			"audience": req.Audience, "userId": req.UserID, "err": err.Error(),
		}})
		return nil, errors.New("作废会话失败")
	}
	if _, err = pipe.Exec(); err != nil {
		l.logger.Error(model.LogMsg{Text: "作废会话失败", Data: map[string]any{
			"audience": req.Audience, "userId": req.UserID, "err": err.Error(),
		}})
		return nil, errors.New("作废会话失败")
	}
	return &types.RevokeSessionRes{}, nil
}
