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

type CreateVersionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewCreateVersionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateVersionLogic {
	return &CreateVersionLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("create_version", ctx)}
}

func (l *CreateVersionLogic) CreateVersion(req *types.CreateVersionReq) (*types.CreateVersionRes, error) {
	updateType := int(req.Type)
	if updateType == 0 {
		updateType = update_models.UpdateTypeSelfHosted
	}
	if updateType != update_models.UpdateTypeSelfHosted && updateType != update_models.UpdateTypeStore {
		return nil, errors.New("type非法：仅支持1（自己升级）或2（商店）")
	}
	// 商店包可留空 fileUrl（可选填商店跳转链接），自己升级的包必须有下载地址。
	if updateType == update_models.UpdateTypeSelfHosted && req.FileUrl == "" {
		return nil, errors.New("fileUrl不能为空")
	}
	var arch update_models.UpdateArchitecture
	if err := l.svcCtx.DB.First(&arch, req.ArchitectureID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("架构不存在")
		}
		l.logger.Error(model.LogMsg{Text: "查询架构失败", Data: map[string]any{"architectureId": req.ArchitectureID, "err": err.Error()}})
		return nil, err
	}

	// 差异化配置整体缺省时存 nil，保持"未填写"语义；给了 Package 就聚合为一列。
	version := update_models.UpdateVersion{
		ArchitectureID: uint(req.ArchitectureID),
		Version:        req.Version,
		FileUrl:        req.FileUrl,
		Description:    req.Description,
		ReleaseNotes:   req.ReleaseNotes,
		Type:           updateType,
		Size:           req.Size,
		Md5:            req.Md5,
		Package:        toModelPackage(req.Package, updateType),
	}
	if err := l.svcCtx.DB.Create(&version).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "创建版本失败", Data: map[string]any{"architectureId": req.ArchitectureID, "version": req.Version, "err": err.Error()}})
		return nil, errors.New("创建版本失败")
	}

	l.logger.Info(model.LogMsg{Text: "创建版本成功", Data: map[string]interface{}{"versionId": version.ID, "version": req.Version}})

	return &types.CreateVersionRes{VersionID: uint64(version.ID)}, nil
}
