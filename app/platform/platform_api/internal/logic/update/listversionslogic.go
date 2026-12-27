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

	"beaver/app/platform/platform_models/update"
	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type ListVersionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewListVersionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListVersionsLogic {
	return &ListVersionsLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("list_versions", ctx)}
}

func (l *ListVersionsLogic) ListVersions(req *types.ListVersionsReq) (*types.ListVersionsRes, error) {
	page := int(req.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 10
	}

	db := l.svcCtx.DB.Model(&update_models.UpdateVersion{})
	if req.ArchitectureID > 0 {
		db = db.Where("architecture_id = ?", req.ArchitectureID)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "统计版本失败", Data: map[string]any{"architectureId": req.ArchitectureID, "err": err.Error()}})
		return nil, err
	}

	var list []update_models.UpdateVersion
	if err := db.Offset((page - 1) * pageSize).Limit(pageSize).Order("created_at DESC").Find(&list).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "查询版本列表失败", Data: map[string]any{"architectureId": req.ArchitectureID, "err": err.Error()}})
		return nil, err
	}

	items := make([]types.VersionItem, 0, len(list))
	for _, ver := range list {
		items = append(items, types.VersionItem{
			VersionID:      uint64(ver.ID),
			ArchitectureID: uint64(ver.ArchitectureID),
			Version:        ver.Version,
			FileUrl:        ver.FileUrl,
			Description:    ver.Description,
			ReleaseNotes:   ver.ReleaseNotes,
			CreatedAt:      ver.CreatedAt.String(),
			UpdatedAt:      ver.UpdatedAt.String(),
			Type:           int(ver.Type),
			Size:           ver.Size,
			Md5:            ver.Md5,
			Package:        toProtoPackage(ver.Package, int(ver.Type)),
		})
	}

	return &types.ListVersionsRes{Total: total, Versions: items}, nil
}
