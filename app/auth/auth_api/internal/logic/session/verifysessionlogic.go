package logic

import (
	"context"
	"encoding/json"

	"beaver/app/auth/auth_api/internal/svc"
	"beaver/app/auth/auth_api/internal/types"

	"github.com/go-redis/redis"
	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type VerifySessionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 校验会话（网关验签后 S2S 调用）
func NewVerifySessionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VerifySessionLogic {
	return &VerifySessionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("VerifySession", ctx),
	}
}

// VerifySession 校验会话：sid 主记录存在且 userId 一致、deviceId 匹配（请求带时）。
// 查不到即失效（重新登录/登出/踢设备/改密当场生效），网关应回 401。
func (l *VerifySessionLogic) VerifySession(req *types.VerifySessionReq) (resp *types.VerifySessionRes, err error) {
	raw, err := l.svcCtx.Redis.Get(sidKey(req.Audience, req.SID)).Result()
	if err == redis.Nil {
		return &types.VerifySessionRes{Valid: false}, nil
	}
	if err != nil {
		return nil, err
	}
	var body sessionBody
	if json.Unmarshal([]byte(raw), &body) != nil {
		return &types.VerifySessionRes{Valid: false}, nil
	}
	valid := body.UserID == req.UserID &&
		(req.DeviceID == "" || body.DeviceID == "" || body.DeviceID == req.DeviceID)
	return &types.VerifySessionRes{Valid: valid, Slot: body.Slot}, nil
}
