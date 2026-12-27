package logic

import (
	"context"
	"encoding/json"
	"errors"

	"beaver/app/auth/auth_api/internal/svc"
	"beaver/app/auth/auth_api/internal/types"

	"github.com/go-redis/redis"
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
// RevokeSession 作废会话：从用户索引 SET 出发，逐条核会话体后删除。
// DeviceID 非空=只踢该设备；空=该用户全端下线，连索引一起删。
func (l *RevokeSessionLogic) RevokeSession(req *types.RevokeSessionReq) (resp *types.RevokeSessionRes, err error) {
	if req.Audience == "" || req.UserID == "" {
		return nil, errors.New("作废会话参数不完整")
	}

	sids, err := l.svcCtx.Redis.SMembers(uidKey(req.Audience, req.UserID)).Result()
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "作废会话失败", Data: map[string]any{
			"audience": req.Audience, "userId": req.UserID, "err": err.Error(),
		}})
		return nil, errors.New("作废会话失败")
	}

	pipe := l.svcCtx.Redis.Pipeline()
	for _, sid := range sids {
		raw, err := l.svcCtx.Redis.Get(sidKey(req.Audience, sid)).Result()
		if err == redis.Nil {
			pipe.SRem(uidKey(req.Audience, req.UserID), sid)
			continue
		}
		if err != nil {
			continue
		}
		var body sessionBody
		if json.Unmarshal([]byte(raw), &body) != nil {
			pipe.SRem(uidKey(req.Audience, req.UserID), sid)
			continue
		}
		if req.DeviceID != "" && body.DeviceID != req.DeviceID {
			continue
		}
		pipe.Del(sidKey(req.Audience, sid))
		pipe.SRem(uidKey(req.Audience, req.UserID), sid)
	}
	if req.DeviceID == "" {
		pipe.Del(uidKey(req.Audience, req.UserID))
	}
	if _, err = pipe.Exec(); err != nil {
		l.logger.Error(model.LogMsg{Text: "作废会话失败", Data: map[string]any{
			"audience": req.Audience, "userId": req.UserID, "err": err.Error(),
		}})
		return nil, errors.New("作废会话失败")
	}
	return &types.RevokeSessionRes{}, nil
}
