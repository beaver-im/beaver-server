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

type ListReleasePoliciesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewListReleasePoliciesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListReleasePoliciesLogic {
	return &ListReleasePoliciesLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("list_release_policies", ctx)}
}

func (l *ListReleasePoliciesLogic) ListReleasePolicies(req *types.ListReleasePoliciesReq) (*types.ListReleasePoliciesRes, error) {
	var list []update_models.UpdateReleasePolicy
	db := l.svcCtx.DB.Model(&update_models.UpdateReleasePolicy{})
	if req.AppID != "" {
		db = db.Where("app_id = ?", req.AppID)
	}
	if err := db.Order("architecture_id ASC").Find(&list).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "查询发版策略列表失败", Data: map[string]any{"appId": req.AppID, "err": err.Error()}})
		return nil, err
	}

	items := make([]types.ReleasePolicyItem, 0, len(list))
	for _, p := range list {
		items = append(items, types.ReleasePolicyItem{
			ID:              uint64(p.ID),
			AppID:           p.AppID,
			ArchitectureID:  uint64(p.ArchitectureID),
			StableVersionID: uint64(p.StableVersionID),
			GrayVersionID:   uint64(p.GrayVersionID),
			RolloutPercent:  uint32(p.RolloutPercent),
			MinVersion:      p.MinVersion,
			ForceUpdate:     p.ForceUpdate,
			IsActive:        p.IsActive,
			StableVersion:   versionLabel(l.svcCtx.DB, p.StableVersionID),
			GrayVersion:     versionLabel(l.svcCtx.DB, p.GrayVersionID),
			CreatedAt:       p.CreatedAt.String(),
			UpdatedAt:       p.UpdatedAt.String(),
		})
	}
	return &types.ListReleasePoliciesRes{Policies: items}, nil
}
