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

type DeleteVersionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewDeleteVersionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteVersionLogic {
	return &DeleteVersionLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("delete_version", ctx)}
}

func (l *DeleteVersionLogic) DeleteVersion(req *types.DeleteVersionReq) (*types.DeleteVersionRes, error) {
	if req.VersionID == 0 {
		return nil, errors.New("版本ID不能为空")
	}

	var version update_models.UpdateVersion
	if err := l.svcCtx.DB.First(&version, req.VersionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("版本不存在")
		}
		l.logger.Error(model.LogMsg{Text: "查询版本失败", Data: map[string]any{"versionId": req.VersionID, "err": err.Error()}})
		return nil, err
	}

	var policies []update_models.UpdateReleasePolicy
	if err := l.svcCtx.DB.Find(&policies).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "查询发版策略失败", Data: map[string]any{"err": err.Error()}})
		return nil, err
	}
	vid := uint(req.VersionID)
	for _, p := range policies {
		if p.StableVersionID == vid || p.GrayVersionID == vid {
			return nil, errors.New("版本已被发版策略引用，请先调整策略")
		}
	}

	if err := l.svcCtx.DB.Delete(&version).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "删除版本失败", Data: map[string]any{"versionId": req.VersionID, "err": err.Error()}})
		return nil, errors.New("删除版本失败")
	}

	l.logger.Info(model.LogMsg{Text: "删除版本成功", Data: map[string]interface{}{"versionId": req.VersionID}})

	return &types.DeleteVersionRes{}, nil
}
