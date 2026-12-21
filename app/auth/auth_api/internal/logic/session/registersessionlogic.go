package logic

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"beaver/app/auth/auth_api/internal/svc"
	"beaver/app/auth/auth_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type RegisterSessionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 注册会话（登录成功后由登录服务 S2S 调用）
func NewRegisterSessionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterSessionLogic {
	return &RegisterSessionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("RegisterSession", ctx),
	}
}

// RegisterSession 写 sid 主记录 + 槽位指针；同一 (user, slot) 的旧 sid 当场删除，
// 保证重新登录让旧 token 立即失效。
func (l *RegisterSessionLogic) RegisterSession(req *types.RegisterSessionReq) (resp *types.RegisterSessionRes, err error) {
	if req.SID == "" || req.Audience == "" || req.UserID == "" || req.TTL <= 0 {
		return nil, errors.New("注册会话参数不完整")
	}
	slot := req.Group
	if slot == "" {
		slot = req.DeviceID
	}

	ttl := time.Duration(req.TTL) * time.Second
	curK := curKey(req.Audience, req.UserID, slot)
	body, err := json.Marshal(sessionBody{UserID: req.UserID, DeviceID: req.DeviceID, Slot: slot})
	if err != nil {
		return nil, errors.New("会话体序列化失败")
	}

	pipe := l.svcCtx.Redis.Pipeline()
	// 同槽位旧 sid 主记录当场删除（指针由下方 Set 覆盖）。
	if oldSid, _ := l.svcCtx.Redis.Get(curK).Result(); oldSid != "" && oldSid != req.SID {
		pipe.Del(sidKey(req.Audience, oldSid))
	}
	pipe.Set(sidKey(req.Audience, req.SID), string(body), ttl)
	pipe.Set(curK, req.SID, ttl)
	if _, err = pipe.Exec(); err != nil {
		l.logger.Error(model.LogMsg{Text: "注册会话失败", Data: map[string]any{
			"audience": req.Audience, "userId": req.UserID, "err": err.Error(),
		}})
		return nil, errors.New("注册会话失败")
	}
	return &types.RegisterSessionRes{}, nil
}
