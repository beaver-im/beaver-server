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
	"errors"
	"context"
	"strings"

	"beaver/app/platform/platform_models/workbench"
	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"github.com/google/uuid"
)

type CreateWorkbenchAppLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewCreateWorkbenchAppLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateWorkbenchAppLogic {
	return &CreateWorkbenchAppLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("create_workbench_app", ctx)}
}

func (l *CreateWorkbenchAppLogic) CreateWorkbenchApp(req *types.CreateWorkbenchAppReq) (*types.CreateWorkbenchAppRes, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("应用名称不能为空")
	}

	appType := int8(req.AppType)
	if appType != 0 && appType != 1 {
		appType = 1
	}
	clientScope := int8(req.ClientScope)
	if clientScope != 0 && clientScope != 1 && clientScope != 2 {
		return nil, errors.New("可见端不合法")
	}

	entryConfig := fromProtoEntryConfig(req.EntryConfig)
	if msg := validateEntryConfig(appType, entryConfig); msg != "" {
		return nil, errors.New(msg)
	}

	statusVal := int8(req.Status)
	if statusVal != 0 && statusVal != 1 {
		return nil, errors.New("状态不合法")
	}
	openMode := int8(req.OpenMode)
	if openMode != 0 && openMode != 1 {
		return nil, errors.New("打开方式不合法")
	}

	app := workbench_models.WorkbenchApp{
		WorkbenchAppID: strings.ReplaceAll(uuid.New().String(), "-", ""),
		Name:           name,
		Description:    strings.TrimSpace(req.Description),
		Icon:           strings.TrimSpace(req.Icon),
		AppType:        appType,
		ClientScope:    clientScope,
		EntryConfig:    entryConfig,
		OpenMode:       openMode,
		Category:       int8(req.Category),
		Sort:           int(req.Sort),
		Status:         statusVal,
		Remark:         strings.TrimSpace(req.Remark),
		CreatedBy:      req.OperatorID,
		LastModifiedBy: req.OperatorID,
	}
	if err := l.svcCtx.DB.Create(&app).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "创建工作台应用失败", Data: map[string]any{"name": name, "err": err.Error()}})
		return nil, errors.New("创建工作台应用失败")
	}

	l.logger.Info(model.LogMsg{Text: "创建工作台应用成功", Data: map[string]interface{}{"workbenchAppId": app.WorkbenchAppID, "name": name}})

	return &types.CreateWorkbenchAppRes{WorkbenchAppID: app.WorkbenchAppID}, nil
}
