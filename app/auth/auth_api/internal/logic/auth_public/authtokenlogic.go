package logic

import (
	"context"
	"errors"

	"beaver/app/auth/auth_api/internal/svc"
	"beaver/app/auth/auth_api/internal/types"
	"beaver/commonconfig"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/s2s"
)

type AuthTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 机器票签发（client_credentials，靠 client_secret 自身鉴权，不走身份闸门）
func NewAuthTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AuthTokenLogic {
	return &AuthTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("AuthToken", ctx),
	}
}

// AuthToken 校验调用方凭据并签发访问秘钥。
//
// fail-closed：注册表里没有该 client、口令不一致，一律拒绝；
// 口令比对走 s2s.AuthenticateClient 的常量时间实现，不做长度/前缀短路。
func (l *AuthTokenLogic) AuthToken(req *types.AuthTokenReq) (resp *types.AuthTokenRes, err error) {
	if req.GrantType != "" && req.GrantType != commonconfig.AuthClientCredentials {
		return nil, errors.New("不支持的授权方式")
	}

	if !s2s.AuthenticateClient(l.svcCtx.Config.S2S.Clients, req.ClientID, req.ClientSecret) {
		l.logger.Error(model.LogMsg{
			Text: "秘钥签发被拒",
			Data: map[string]any{"clientID": req.ClientID},
		})
		return nil, errors.New("invalid_client")
	}

	signed, err := s2s.Issue(
		l.svcCtx.Config.S2S.Secret,
		l.svcCtx.Config.Name,
		req.ClientID,
		s2s.AudienceCore,
		s2s.S2STTL,
	)
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "签发访问秘钥失败",
			Data: map[string]any{"clientID": req.ClientID, "err": err.Error()},
		})
		return nil, err
	}

	return &types.AuthTokenRes{
		AccessToken: signed,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s2s.S2STTL.Seconds()),
	}, nil
}
