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

type UpsertReleasePolicyLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewUpsertReleasePolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertReleasePolicyLogic {
	return &UpsertReleasePolicyLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("upsert_release_policy", ctx)}
}

func (l *UpsertReleasePolicyLogic) UpsertReleasePolicy(req *types.UpsertReleasePolicyReq) (*types.UpsertReleasePolicyRes, error) {
	if req.AppID == "" || req.ArchitectureID == 0 {
		return nil, errors.New("应用ID和架构ID不能为空")
	}
	if req.RolloutPercent > 100 {
		return nil, errors.New("灰度比例不能超过100")
	}
	if req.GrayVersionID > 0 && req.RolloutPercent == 0 {
		return nil, errors.New("配置灰度版本时必须设置灰度比例")
	}
	if req.StableVersionID == 0 {
		return nil, errors.New("请选择正式版")
	}

	if err := l.ensureVersionBelongs(req.ArchitectureID, req.StableVersionID); err != nil {
		return nil, err
	}
	if req.GrayVersionID > 0 {
		if err := l.ensureVersionBelongs(req.ArchitectureID, req.GrayVersionID); err != nil {
			return nil, err
		}
	}

	var policy update_models.UpdateReleasePolicy
	err := l.svcCtx.DB.Where("architecture_id = ?", req.ArchitectureID).First(&policy).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		policy = update_models.UpdateReleasePolicy{
			AppID:           req.AppID,
			ArchitectureID:  uint(req.ArchitectureID),
			StableVersionID: uint(req.StableVersionID),
			GrayVersionID:   uint(req.GrayVersionID),
			RolloutPercent:  uint(req.RolloutPercent),
			MinVersion:      req.MinVersion,
			ForceUpdate:     req.ForceUpdate,
			IsActive:        req.IsActive,
		}
		if err := l.svcCtx.DB.Create(&policy).Error; err != nil {
			l.logger.Error(model.LogMsg{Text: "创建发版策略失败", Data: map[string]any{"appId": req.AppID, "architectureId": req.ArchitectureID, "err": err.Error()}})
			return nil, errors.New("创建发版策略失败")
		}
		l.logger.Info(model.LogMsg{Text: "创建发版策略成功", Data: map[string]interface{}{"id": policy.ID, "appId": req.AppID, "architectureId": req.ArchitectureID}})
		return &types.UpsertReleasePolicyRes{ID: uint64(policy.ID)}, nil
	}
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "查询发版策略失败", Data: map[string]any{"architectureId": req.ArchitectureID, "err": err.Error()}})
		return nil, err
	}

	policy.StableVersionID = uint(req.StableVersionID)
	policy.GrayVersionID = uint(req.GrayVersionID)
	policy.RolloutPercent = uint(req.RolloutPercent)
	policy.MinVersion = req.MinVersion
	policy.ForceUpdate = req.ForceUpdate
	policy.IsActive = req.IsActive
	if err := l.svcCtx.DB.Save(&policy).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "更新发版策略失败", Data: map[string]any{"id": policy.ID, "err": err.Error()}})
		return nil, errors.New("更新发版策略失败")
	}
	l.logger.Info(model.LogMsg{Text: "更新发版策略成功", Data: map[string]interface{}{"id": policy.ID, "appId": req.AppID, "architectureId": req.ArchitectureID}})
	return &types.UpsertReleasePolicyRes{ID: uint64(policy.ID)}, nil
}

func (l *UpsertReleasePolicyLogic) ensureVersionBelongs(architectureID, versionID uint64) error {
	var version update_models.UpdateVersion
	if err := l.svcCtx.DB.First(&version, versionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("版本不存在")
		}
		l.logger.Error(model.LogMsg{Text: "查询版本归属失败", Data: map[string]any{"versionId": versionID, "err": err.Error()}})
		return err
	}
	if version.ArchitectureID != uint(architectureID) {
		return errors.New("版本不属于当前架构")
	}
	return nil
}

func versionLabel(db *gorm.DB, versionID uint) string {
	if versionID == 0 {
		return ""
	}
	var v update_models.UpdateVersion
	if err := db.First(&v, versionID).Error; err != nil {
		return ""
	}
	return v.Version
}
