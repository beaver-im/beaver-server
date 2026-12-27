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

type UpdateWorkbenchAppLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewUpdateWorkbenchAppLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateWorkbenchAppLogic {
	return &UpdateWorkbenchAppLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("update_workbench_app", ctx)}
}

func (l *UpdateWorkbenchAppLogic) UpdateWorkbenchApp(req *types.UpdateWorkbenchAppReq) (*types.UpdateWorkbenchAppRes, error) {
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

	updates := map[string]interface{}{
		"last_modified_by": req.OperatorID,
	}
	if name := strings.TrimSpace(req.Name); name != "" {
		updates["name"] = name
	}
	if req.Description != "" {
		updates["description"] = strings.TrimSpace(req.Description)
	}
	if req.Icon != "" {
		updates["icon"] = strings.TrimSpace(req.Icon)
	}
	if req.Remark != "" {
		updates["remark"] = strings.TrimSpace(req.Remark)
	}

	nextAppType := app.AppType
	if req.AppType != nil {
		appType := int8(*req.AppType)
		if appType != 0 && appType != 1 {
			return nil, errors.New("应用类型不合法")
		}
		updates["app_type"] = appType
		nextAppType = appType
	}
	if req.ClientScope != nil {
		clientScope := int8(*req.ClientScope)
		if clientScope != 0 && clientScope != 1 && clientScope != 2 {
			return nil, errors.New("可见端不合法")
		}
		updates["client_scope"] = clientScope
	}
	if req.EntryConfig != nil {
		entryConfig := fromProtoEntryConfig(req.EntryConfig)
		if msg := validateEntryConfig(nextAppType, entryConfig); msg != "" {
			return nil, errors.New(msg)
		}
		updates["entry_config"] = entryConfig
	}
	if req.Category != nil {
		updates["category"] = int8(*req.Category)
	}
	if req.Sort != nil {
		updates["sort"] = int(*req.Sort)
	}
	if req.Status != nil {
		statusVal := int8(*req.Status)
		if statusVal != 0 && statusVal != 1 {
			return nil, errors.New("状态不合法")
		}
		updates["status"] = statusVal
	}
	if req.OpenMode != nil {
		openMode := int8(*req.OpenMode)
		if openMode != 0 && openMode != 1 {
			return nil, errors.New("打开方式不合法")
		}
		updates["open_mode"] = openMode
	}

	if err := l.svcCtx.DB.Model(&app).Updates(updates).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "更新工作台应用失败", Data: map[string]any{"workbenchAppId": req.WorkbenchAppID, "err": err.Error()}})
		return nil, errors.New("更新工作台应用失败")
	}

	l.logger.Info(model.LogMsg{Text: "更新工作台应用成功", Data: map[string]interface{}{"workbenchAppId": req.WorkbenchAppID, "operatorId": req.OperatorID}})

	return &types.UpdateWorkbenchAppRes{}, nil
}
