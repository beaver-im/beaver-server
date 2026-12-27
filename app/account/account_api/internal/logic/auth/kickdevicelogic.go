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
	pushcli "beaver/remote/push"
	"context"
	"errors"

	"beaver/app/account/account_api/internal/svc"
	"beaver/app/account/account_api/internal/types"
	auth_models "beaver/app/account/account_models/auth"
	"beaver/common/wsEnum/wsCommandConst"
	"beaver/common/wsEnum/wsTypeConst"
	authcli "beaver/remote/auth"
	remotetype "beaver/types/remote/auth"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/jwts"
)

type KickDeviceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewKickDeviceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *KickDeviceLogic {
	return &KickDeviceLogic{
		ctx:    ctx,
		logger: beaverlog.New("kick_device", ctx),
		svcCtx: svcCtx,
	}
}

func (l *KickDeviceLogic) KickDevice(req *types.KickDeviceReq) (*types.KickDeviceRes, error) {
	var device auth_models.AuthDeviceModel
	if err := l.svcCtx.DB.Where("user_id = ? AND device_id = ?", req.UserID, req.DeviceID).
		First(&device).Error; err != nil {
		l.logger.Warn(model.LogMsg{
			Text: "踢出设备不存在",
			Data: map[string]any{"userId": req.UserID, "deviceId": req.DeviceID, "err": err.Error()},
		})
		return nil, errors.New("设备不存在")
	}

	// 作废鉴权中心会话：踢设备后该设备 token 立即失效。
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

	l.svcCtx.DB.Model(&device).Update("is_active", false)

	go func() {
		payload := map[string]interface{}{
			"command":  wsCommandConst.USER_PROFILE,
			"type":     wsTypeConst.UserKickReceive,
			"senderId": req.UserID,
			"targetId": req.UserID,
			"body": map[string]interface{}{
				"deviceId": req.DeviceID,
				"reason":   "kicked_by_user",
			},
			"conversationId": "",
		}
		pushcli.SendRealtimeApi(context.Background(), "sync", payload)
	}()

	l.logger.Info(model.LogMsg{
		Text: "用户踢出设备成功",
		Data: map[string]interface{}{
			"userId":   req.UserID,
			"deviceId": req.DeviceID,
		},
	})
	return &types.KickDeviceRes{}, nil
}
