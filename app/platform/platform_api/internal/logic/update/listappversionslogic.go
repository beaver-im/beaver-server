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
	"errors"
	"context"

	"beaver/app/platform/platform_models/update"
	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

)

type ListAppVersionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewListAppVersionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAppVersionsLogic {
	return &ListAppVersionsLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("list_app_versions", ctx)}
}

func (l *ListAppVersionsLogic) ListAppVersions(req *types.ListAppVersionsReq) (*types.ListAppVersionsRes, error) {
	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 10
	}

	db := l.svcCtx.DB.Model(&update_models.UpdateArchitecture{}).Where("is_active = ?", true)
	if req.AppID != "" {
		db = db.Where("app_id = ?", req.AppID)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "统计架构失败", Data: map[string]any{"appId": req.AppID, "err": err.Error()}})
		return nil, errors.New("获取架构总数失败")
	}

	var architectures []update_models.UpdateArchitecture
	if err := db.Offset((page - 1) * pageSize).Limit(pageSize).Order("created_at DESC").Find(&architectures).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "查询架构失败", Data: map[string]any{"appId": req.AppID, "err": err.Error()}})
		return nil, errors.New("获取架构列表失败")
	}

	items := make([]types.AppVersionsArchItem, 0, len(architectures))
	for _, arch := range architectures {
		var versions []update_models.UpdateVersion
		if err := l.svcCtx.DB.Where("architecture_id = ?", arch.ID).Order("created_at DESC").Find(&versions).Error; err != nil {
			l.logger.Error(model.LogMsg{Text: "查询架构版本失败", Data: map[string]any{"archId": arch.ID, "err": err.Error()}})
			continue
		}

		briefs := make([]types.AppVersionBrief, 0, len(versions))
		for _, ver := range versions {
			briefs = append(briefs, types.AppVersionBrief{
				VersionID: uint64(ver.ID),
				Version:   ver.Version,
			})
		}

		items = append(items, types.AppVersionsArchItem{
			ArchitectureID: uint64(arch.ID),
			ArchID:         uint32(arch.ArchID),
			Description:    arch.Description,
			Versions:       briefs,
		})
	}

	return &types.ListAppVersionsRes{Total: total, Architectures: items}, nil
}
