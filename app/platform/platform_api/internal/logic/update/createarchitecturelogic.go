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

package update

import (
	"context"
	"errors"

	"beaver/app/platform/platform_models/update"
	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"gorm.io/gorm"
)

type CreateArchitectureLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewCreateArchitectureLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateArchitectureLogic {
	return &CreateArchitectureLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("create_architecture", ctx)}
}

func (l *CreateArchitectureLogic) CreateArchitecture(req *types.CreateArchitectureReq) (*types.CreateArchitectureRes, error) {
	var app update_models.UpdateApp
	if err := l.svcCtx.DB.Where("app_id = ?", req.AppID).First(&app).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("应用不存在")
		}
		l.logger.Error(model.LogMsg{Text: "查询应用失败", Data: map[string]any{"appId": req.AppID, "err": err.Error()}})
		return nil, err
	}

	var existing update_models.UpdateArchitecture
	if err := l.svcCtx.DB.Where("app_id = ? AND platform_id = ? AND arch_id = ?", req.AppID, req.PlatformID, req.ArchID).First(&existing).Error; err == nil {
		return nil, errors.New("架构已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		l.logger.Error(model.LogMsg{Text: "查询架构唯一性失败", Data: map[string]any{"appId": req.AppID, "err": err.Error()}})
		return nil, err
	}

	arch := update_models.UpdateArchitecture{
		AppID:       req.AppID,
		PlatformID:  uint(req.PlatformID),
		ArchID:      uint(req.ArchID),
		Description: req.Description,
		IsActive:    true,
	}
	if err := l.svcCtx.DB.Create(&arch).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "创建架构失败", Data: map[string]any{"appId": req.AppID, "err": err.Error()}})
		return nil, errors.New("创建架构失败")
	}

	l.logger.Info(model.LogMsg{Text: "创建架构成功", Data: map[string]interface{}{"appId": req.AppID, "archId": arch.ID}})

	return &types.CreateArchitectureRes{ID: uint64(arch.ID)}, nil
}
