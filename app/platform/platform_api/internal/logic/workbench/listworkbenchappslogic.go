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
	"sort"

	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	workbench_models "beaver/app/platform/platform_models/workbench"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type ListWorkbenchAppsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewListWorkbenchAppsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListWorkbenchAppsLogic {
	return &ListWorkbenchAppsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("list_workbench_apps", ctx),
	}
}

func workbenchCategoryName(category int) string {
	switch category {
	case 1:
		return "办公"
	case 2:
		return "审批"
	case 3:
		return "效率"
	case 4:
		return "其他"
	default:
		return "默认"
	}
}

func (l *ListWorkbenchAppsLogic) ListWorkbenchApps(req *types.ListWorkbenchAppsReq) (*types.ListWorkbenchAppsRes, error) {
	if req.UserID == "" {
		return nil, errors.New("用户ID不能为空")
	}

	db := l.svcCtx.DB.Model(&workbench_models.WorkbenchApp{}).Where("status = ?", 1)
	// client_scope: 0=全部端可见；1/2 仅对应端；请求 1/2 时同时返回 0
	if req.ClientScope == 1 || req.ClientScope == 2 {
		db = db.Where("client_scope IN ?", []int8{0, int8(req.ClientScope)})
	}
	var apps []workbench_models.WorkbenchApp
	if err := db.Order("sort ASC, id DESC").Find(&apps).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "获取工作台应用列表失败", Data: map[string]any{"userId": req.UserID, "err": err.Error()}})
		return nil, errors.New("获取工作台应用列表失败")
	}

	grouped := make(map[int][]types.ListWorkbenchAppsItem)
	for _, app := range apps {
		entry := types.WorkbenchEntryConfig{}
		if app.EntryConfig.Type == 0 || app.EntryConfig.Type == 1 {
			entry = types.WorkbenchEntryConfig{
				Type:   int(app.EntryConfig.Type),
				PC:     app.EntryConfig.PC,
				Mobile: app.EntryConfig.Mobile,
			}
		}
		category := int(app.Category)
		grouped[category] = append(grouped[category], types.ListWorkbenchAppsItem{
			WorkbenchAppID: app.WorkbenchAppID,
			Name:           app.Name,
			Description:    app.Description,
			Icon:           app.Icon,
			AppType:        int(app.AppType),
			ClientScope:    int(app.ClientScope),
			EntryConfig:    entry,
			Category:       category,
			Sort:           int(app.Sort),
			OpenMode:       int(app.OpenMode),
		})
	}

	categories := make([]int, 0, len(grouped))
	for category := range grouped {
		categories = append(categories, category)
	}
	sort.Ints(categories)

	groups := make([]types.ListWorkbenchAppsGroup, 0, len(categories))
	for _, category := range categories {
		groups = append(groups, types.ListWorkbenchAppsGroup{
			Category:     category,
			CategoryName: workbenchCategoryName(category),
			List:         grouped[category],
		})
	}

	return &types.ListWorkbenchAppsRes{Groups: groups}, nil
}
