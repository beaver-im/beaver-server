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
	auth_models "beaver/app/account/account_models/auth"
	"beaver/core/coreonline"
	authcli "beaver/remote/auth"
	remotetype "beaver/types/remote/auth"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/jwts"
)

type GetDevicesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewGetDevicesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDevicesLogic {
	return &GetDevicesLogic{
		ctx:    ctx,
		logger: beaverlog.New("get_devices", ctx),
		svcCtx: svcCtx,
	}
}

func (l *GetDevicesLogic) GetDevices(req *types.GetDevicesReq) (*types.GetDevicesRes, error) {
	var devices []auth_models.AuthDeviceModel
	if err := l.svcCtx.DB.Where("user_id = ?", req.UserID).Order("last_login_time DESC").Find(&devices).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询设备失败",
			Data: map[string]any{"userId": req.UserID, "err": err.Error()},
		})
		return nil, err
	}

	onlineDeviceIDs := make(map[string]bool)
	// 会话槽位→设备映射取自鉴权中心（会话唯一真源）。
	sessions, err := authcli.ListSessionsApi(l.ctx, remotetype.ListSessionsReq{
		Audience: jwts.AudienceUser,
		UserID:   req.UserID,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询会话列表失败",
			Data: map[string]any{"userId": req.UserID, "err": err.Error()},
		})
		return nil, err
	}
	for _, s := range sessions.Sessions {
		if coreonline.IsSlotOnline(l.svcCtx.Redis, req.UserID, s.Slot) {
			onlineDeviceIDs[s.DeviceID] = true
		}
	}

	list := make([]types.DeviceInfo, 0, len(devices))
	for _, d := range devices {
		if !d.IsActive {
			continue
		}
		list = append(list, types.DeviceInfo{
			DeviceID:        d.DeviceID,
			DeviceType:      d.DeviceType,
			DeviceOS:        d.DeviceOS,
			DeviceModel:     d.DeviceModel,
			DeviceOSVersion: d.DeviceOsVersion,
			DeviceName:      d.DeviceName,
			LastLoginTime:   d.LastLoginTime.Format("2006-01-02 15:04:05"),
			IsOnline:        onlineDeviceIDs[d.DeviceID],
			LastLoginIP:     d.LastLoginIP,
		})
	}
	return &types.GetDevicesRes{Devices: list}, nil
}
