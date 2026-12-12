/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package logic

import (
	"context"
	"errors"

	"beaver/app/account/account_api/internal/svc"
	"beaver/app/account/account_api/internal/types"
	accttypes "beaver/app/account/account_rpc/pb"
	"beaver/remote/open"
	opentype "beaver/types/remote/open"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/device"
)

type OAuthCodeLoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewOAuthCodeLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OAuthCodeLoginLogic {
	return &OAuthCodeLoginLogic{
		ctx:    ctx,
		logger: beaverlog.New("oauth_code_login", ctx),
		svcCtx: svcCtx,
	}
}

func (l *OAuthCodeLoginLogic) OAuthCodeLogin(req *types.OAuthCodeLoginReq, client device.ClientIdentity) (*types.OAuthCodeLoginRes, error) {
	if req.OauthId == "" {
		return nil, errors.New("oauthId 不能为空")
	}
	if req.Code == "" {
		return nil, errors.New("授权码不能为空")
	}

	rpcResp, err := open.ExchangeTokenApi(l.ctx, nil, &opentype.ExchangeTokenReq{
		OauthId: req.OauthId,
		Code:    req.Code,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "OAuth换取令牌失败",
			Data: map[string]any{"oauthId": req.OauthId, "err": err.Error()},
		})
		return nil, errors.New("授权码无效或已过期")
	}
	if rpcResp.UserId == "" {
		return nil, errors.New("授权码换取用户信息失败")
	}

	userRes, err := l.svcCtx.UserRpc.UserInfo(l.ctx, &accttypes.UserInfoReq{
		UserID: rpcResp.UserId,
	})
	if err != nil || userRes.UserInfo == nil {
		return nil, errors.New("用户不存在")
	}
	userInfo := userRes.UserInfo

	token, err := bindUserLogin(
		l.svcCtx.DB, l.svcCtx.Redis,
		userInfo.UserId, userInfo.NickName, req.DeviceID, req.ClientIP, client,
		l.svcCtx.Config.Auth.User.AccessSecret, l.svcCtx.Config.Auth.User.AccessExpire,
		nil,
	)
	if err != nil {
		return nil, err
	}

	l.logger.Info(model.LogMsg{
		Text: "OAuth授权码登录成功",
		Data: map[string]interface{}{
			"userId":      userInfo.UserId,
			"oauthId":     req.OauthId,
			"deviceGroup": client.Slot,
		},
	})

	return &types.OAuthCodeLoginRes{Token: token, UserID: userInfo.UserId}, nil
}
