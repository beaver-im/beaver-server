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
	authcli "beaver/remote/auth"
	remotetype "beaver/types/remote/auth"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/jwts"
)

type AuthenticationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewAuthenticationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AuthenticationLogic {
	return &AuthenticationLogic{
		ctx:    ctx,
		logger: beaverlog.New("authentication", ctx),
		svcCtx: svcCtx,
	}
}

func (l *AuthenticationLogic) Authentication(req *types.AuthenticationReq) (*types.AuthenticationRes, error) {
	if req.Token == "" {
		return nil, errors.New("token不能为空")
	}

	claims, err := jwts.ParseToken(req.Token, l.svcCtx.Config.Auth.User.AccessSecret)
	if err != nil {
		l.logger.Warn(model.LogMsg{
			Text: "令牌解析失败",
			Data: map[string]any{"err": err.Error()},
		})
		return nil, errors.New("认证失败")
	}

	// 会话权威在鉴权中心：sid 查不到即失效（重新登录/登出/踢设备/改密当场生效）。
	res, err := authcli.VerifySessionApi(l.ctx, remotetype.VerifySessionReq{
		SID:      claims.SID,
		Audience: jwts.AudienceUser,
		UserID:   claims.UserID,
		DeviceID: claims.DeviceID,
	})
	if err != nil || res == nil || !res.Valid {
		l.logger.Warn(model.LogMsg{
			Text: "令牌已失效",
			Data: map[string]any{"userId": claims.UserID, "err": errStr(err)},
		})
		return nil, errors.New("token已失效")
	}

	return &types.AuthenticationRes{UserID: claims.UserID}, nil
}

func errStr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
