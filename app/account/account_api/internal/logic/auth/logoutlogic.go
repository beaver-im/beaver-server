/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 Apache-2.0 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the Apache License, Version 2.0.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package logic

import (
	"context"

	"beaver/app/account/account_api/internal/svc"
	"beaver/app/account/account_api/internal/types"
	authcli "beaver/remote/auth"
	remotetype "beaver/types/remote/auth"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/device"
	"beaver/utils/jwts"
)

type LogoutLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{
		ctx:    ctx,
		logger: beaverlog.New("logout", ctx),
		svcCtx: svcCtx,
	}
}

func (l *LogoutLogic) Logout(req *types.LogoutReq) (*types.LogoutRes, error) {
	// 作废鉴权中心会话：按设备精确作废当前登录态，旧 token 立即失效。
	if err := authcli.RevokeSessionApi(l.ctx, remotetype.RevokeSessionReq{
		Audience: jwts.AudienceUser,
		UserID:   req.UserID,
		DeviceID: req.DeviceID,
	}); err != nil {
		l.logger.Error(model.LogMsg{
			Text: "作废会话失败",
			Data: map[string]any{"userId": req.UserID, "deviceId": req.DeviceID, "err": err.Error()},
		})
		return nil, err
	}

	if err := device.Deactivate(l.svcCtx.DB, req.UserID, req.DeviceID); err != nil {
		l.logger.Error(model.LogMsg{
			Text: "登出禁用设备失败",
			Data: map[string]any{"userId": req.UserID, "deviceId": req.DeviceID, "err": err.Error()},
		})
		return nil, err
	}

	l.logger.Info(model.LogMsg{
		Text: "用户登出成功",
		Data: map[string]interface{}{"userId": req.UserID, "deviceId": req.DeviceID},
	})
	return &types.LogoutRes{}, nil
}
