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

package authlogic

import (
	"context"

	auth_models "beaver/app/account/account_models/auth"
	"beaver/app/account/account_rpc/internal/svc"
	"beaver/app/account/account_rpc/pb"
	"beaver/core/coreonline"
	authcli "beaver/remote/auth"
	remotetype "beaver/types/remote/auth"
	"beaver/utils/jwts"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type ListUserDevicesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewListUserDevicesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUserDevicesLogic {
	return &ListUserDevicesLogic{
		ctx:    ctx,
		logger: beaverlog.New("list_user_devices", ctx),
		svcCtx: svcCtx,
	}
}

func (l *ListUserDevicesLogic) ListUserDevices(in *pb.ListUserDevicesReq) (*pb.ListUserDevicesRes, error) {
	var devices []auth_models.AuthDeviceModel
	if err := l.svcCtx.DB.Where("user_id = ? AND is_active = ?", in.UserId, true).
		Order("last_login_time DESC").
		Find(&devices).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询用户设备失败",
			Data: map[string]any{"userId": in.UserId, "err": err.Error()},
		})
		return nil, err
	}

	onlineDeviceIDs := make(map[string]bool)
	// 会话槽位→设备映射取自鉴权中心（会话唯一真源）。
	sessions, err := authcli.ListSessionsApi(l.ctx, remotetype.ListSessionsReq{
		Audience: jwts.AudienceUser,
		UserID:   in.UserId,
	})
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询会话列表失败",
			Data: map[string]any{"userId": in.UserId, "err": err.Error()},
		})
		return nil, err
	}
	for _, s := range sessions.Sessions {
		if coreonline.IsSlotOnline(l.svcCtx.Redis, in.UserId, s.Slot) {
			onlineDeviceIDs[s.DeviceID] = true
		}
	}

	list := make([]*pb.UserDeviceItem, 0, len(devices))
	for _, d := range devices {
		list = append(list, &pb.UserDeviceItem{
			DeviceId:        d.DeviceID,
			DeviceType:      d.DeviceType,
			DeviceOs:        d.DeviceOS,
			DeviceModel:     d.DeviceModel,
			DeviceOsVersion: d.DeviceOsVersion,
			DeviceName:      d.DeviceName,
			LastLoginTime:   d.LastLoginTime.Format("2006-01-02 15:04:05"),
			LastLoginIp:     d.LastLoginIP,
			IsOnline:        onlineDeviceIDs[d.DeviceID],
		})
	}

	l.logger.Info(model.LogMsg{
		Text: "查询用户设备成功",
		Data: map[string]any{
			"userId":      in.UserId,
			"count":       len(list),
			"onlineCount": len(onlineDeviceIDs),
		},
	})
	return &pb.ListUserDevicesRes{List: list}, nil
}
