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

package workbench

import (
	"context"
	"errors"
	"strings"

	"beaver/app/platform/platform_models/workbench"
	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"gorm.io/gorm"
)

type GetWorkbenchAppLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewGetWorkbenchAppLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetWorkbenchAppLogic {
	return &GetWorkbenchAppLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("get_workbench_app", ctx)}
}

func (l *GetWorkbenchAppLogic) GetWorkbenchApp(req *types.GetWorkbenchAppReq) (*types.GetWorkbenchAppRes, error) {
	if strings.TrimSpace(req.WorkbenchAppID) == "" {
		return nil, errors.New("应用 ID 不能为空")
	}

	var app workbench_models.WorkbenchApp
	if err := l.svcCtx.DB.Where("workbench_app_id = ?", req.WorkbenchAppID).First(&app).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("工作台应用不存在")
		}
		l.logger.Error(model.LogMsg{Text: "查询工作台应用失败", Data: map[string]any{"workbenchAppId": req.WorkbenchAppID, "err": err.Error()}})
		return nil, err
	}

	return &types.GetWorkbenchAppRes{App: toWorkbenchAppItem(app)}, nil
}
