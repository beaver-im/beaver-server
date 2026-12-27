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
	"strings"
	"time"

	"beaver/app/platform/platform_models/workbench"
	"beaver/app/platform/platform_api/internal/types"
)

func toProtoEntryConfig(cfg workbench_models.WorkbenchEntryConfig) *types.WorkbenchEntryConfig {
	return &types.WorkbenchEntryConfig{
		Type:   int(cfg.Type),
		PC:     cfg.PC,
		Mobile: cfg.Mobile,
	}
}

func fromProtoEntryConfig(cfg *types.WorkbenchEntryConfig) workbench_models.WorkbenchEntryConfig {
	if cfg == nil {
		return workbench_models.WorkbenchEntryConfig{}
	}
	return workbench_models.WorkbenchEntryConfig{
		Type:   int8(cfg.Type),
		PC:     strings.TrimSpace(cfg.PC),
		Mobile: strings.TrimSpace(cfg.Mobile),
	}
}

func toWorkbenchAppItem(app workbench_models.WorkbenchApp) *types.WorkbenchAppItem {
	return &types.WorkbenchAppItem{
		ID:             uint64(app.ID),
		WorkbenchAppID: app.WorkbenchAppID,
		Name:           app.Name,
		Description:    app.Description,
		Icon:           app.Icon,
		AppType:        int32(app.AppType),
		ClientScope:    int32(app.ClientScope),
		EntryConfig:    toProtoEntryConfig(app.EntryConfig),
		OpenMode:       int32(app.OpenMode),
		Category:       int32(app.Category),
		Sort:           int32(app.Sort),
		Status:         int32(app.Status),
		CreatedBy:      app.CreatedBy,
		LastModifiedBy: app.LastModifiedBy,
		Remark:         app.Remark,
		CreatedAt:      time.Time(app.CreatedAt).Format(time.RFC3339),
		UpdatedAt:      time.Time(app.UpdatedAt).Format(time.RFC3339),
	}
}


func validateEntryConfig(appType int8, cfg workbench_models.WorkbenchEntryConfig) string {
	// type: 0 路由，1 URL；appType: 0 内部，1 第三方
	if cfg.Type != 0 && cfg.Type != 1 {
		return "入口类型不合法"
	}
	if appType == 0 && cfg.Type != 0 {
		return "内部应用入口类型须为路由"
	}
	if appType == 1 && cfg.Type != 1 {
		return "第三方应用入口类型须为 URL"
	}
	if strings.TrimSpace(cfg.PC) == "" && strings.TrimSpace(cfg.Mobile) == "" {
		return "PC / 移动端入口至少填写一个"
	}
	if cfg.Type == 1 {
		for _, u := range []string{cfg.PC, cfg.Mobile} {
			u = strings.TrimSpace(u)
			if u == "" {
				continue
			}
			if !strings.HasPrefix(strings.ToLower(u), "http://") && !strings.HasPrefix(strings.ToLower(u), "https://") {
				return "H5 入口须以 http:// 或 https:// 开头"
			}
		}
	}
	return ""
}
