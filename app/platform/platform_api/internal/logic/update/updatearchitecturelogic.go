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

type UpdateArchitectureLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewUpdateArchitectureLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateArchitectureLogic {
	return &UpdateArchitectureLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("update_architecture", ctx)}
}

func (l *UpdateArchitectureLogic) UpdateArchitecture(req *types.UpdateArchitectureReq) (*types.UpdateArchitectureRes, error) {
	var arch update_models.UpdateArchitecture
	if err := l.svcCtx.DB.First(&arch, req.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("架构不存在")
		}
		l.logger.Error(model.LogMsg{Text: "查询架构失败", Data: map[string]any{"id": req.ID, "err": err.Error()}})
		return nil, err
	}

	updates := map[string]interface{}{"is_active": req.IsActive}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if err := l.svcCtx.DB.Model(&arch).Updates(updates).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "更新架构失败", Data: map[string]any{"id": req.ID, "err": err.Error()}})
		return nil, errors.New("更新架构失败")
	}

	l.logger.Info(model.LogMsg{Text: "更新架构成功", Data: map[string]interface{}{"id": req.ID, "isActive": req.IsActive}})

	return &types.UpdateArchitectureRes{}, nil
}
