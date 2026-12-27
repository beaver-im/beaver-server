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
	"strings"

	"beaver/app/platform/platform_models/update"
	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type CreateAppLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewCreateAppLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateAppLogic {
	return &CreateAppLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("create_app", ctx)}
}

func (l *CreateAppLogic) CreateApp(req *types.CreateAppReq) (*types.CreateAppRes, error) {
	var existing update_models.UpdateApp
	if err := l.svcCtx.DB.Where("name = ?", req.Name).First(&existing).Error; err == nil {
		return nil, errors.New("应用名称已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		l.logger.Error(model.LogMsg{Text: "查询应用名称唯一性失败", Data: map[string]any{"name": req.Name, "err": err.Error()}})
		return nil, err
	}

	app := update_models.UpdateApp{
		Name:        req.Name,
		AppID:       strings.ReplaceAll(uuid.New().String(), "-", ""),
		Description: req.Description,
		IsActive:    true,
	}
	if err := l.svcCtx.DB.Create(&app).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "创建应用失败", Data: map[string]any{"name": req.Name, "err": err.Error()}})
		return nil, errors.New("创建应用失败")
	}

	l.logger.Info(model.LogMsg{Text: "创建应用成功", Data: map[string]interface{}{"appId": app.AppID, "name": req.Name}})

	return &types.CreateAppRes{ID: uint64(app.ID), AppID: app.AppID}, nil
}
