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

package update_public

import (
	"context"
	"errors"
	"fmt"

	"beaver/app/platform/platform_api/internal/svc"
	update_models "beaver/app/platform/platform_models/update"
	"beaver/common/identity"
	"beaver/core/coreupdate"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"gorm.io/gorm"
)

// UpdateDecision 是共享决策链的输出：命中架构、目标版本与决策细节。
// JSON latest 与动态 latest.yml 两条链路都消费它，避免各自复制一份 Resolve 流程。
type UpdateDecision struct {
	ArchitectureID uint
	Target         *update_models.UpdateVersion
	ResolveResult  coreupdate.ResolveResult
}

// ResolveUpdateDecision 复用「应用 -> 架构 -> 发布策略 -> coreupdate.Resolve -> 目标版本」链路。
// 返回 (nil, nil) 表示当前设备没有可用更新；返回 error 表示查询失败或入参无效。
func ResolveUpdateDecision(ctx context.Context, svcCtx *svc.ServiceContext, logger *beaverlog.Logger,
	appID string, platformID, archID uint, deviceID, currentVersion string) (*UpdateDecision, error) {
	if archID == 0 {
		return nil, nil
	}

	var app update_models.UpdateApp
	if err := svcCtx.DB.Where("app_id = ? AND is_active = ?", appID, true).First(&app).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("应用不存在或已停用")
		}
		logger.Error(model.LogMsg{Text: "查询应用失败", Data: map[string]any{"appId": appID, "err": err.Error()}})
		return nil, fmt.Errorf("查询应用失败")
	}

	var architecture update_models.UpdateArchitecture
	if err := svcCtx.DB.Where("app_id = ? AND platform_id = ? AND arch_id = ? AND is_active = ?",
		appID, platformID, archID, true).First(&architecture).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("不支持的平台或架构")
		}
		logger.Error(model.LogMsg{Text: "查询架构失败", Data: map[string]any{"appId": appID, "platformId": platformID, "archId": archID, "err": err.Error()}})
		return nil, fmt.Errorf("查询架构失败")
	}

	stableID, grayID, rollout, minVer, forceFlag, active := loadPolicy(svcCtx, architecture)
	resolved := coreupdate.Resolve(coreupdate.ResolveInput{
		AppID:           appID,
		ArchitectureID:  architecture.ID,
		DeviceID:        deviceID,
		UserID:          identity.UserID(ctx),
		CurrentVersion:  currentVersion,
		StableVersionID: stableID,
		GrayVersionID:   grayID,
		RolloutPercent:  rollout,
		MinVersion:      minVer,
		ForceUpdate:     forceFlag,
		PolicyActive:    active,
	})
	if resolved.TargetVersionID == 0 {
		return nil, nil
	}

	var target update_models.UpdateVersion
	if err := svcCtx.DB.First(&target, resolved.TargetVersionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.Error(model.LogMsg{Text: "查询目标版本失败", Data: map[string]any{"targetVersionId": resolved.TargetVersionID, "err": err.Error()}})
		return nil, fmt.Errorf("查询目标版本失败")
	}

	if !coreupdate.CompareVersion(target.Version, currentVersion) {
		return nil, nil
	}

	return &UpdateDecision{
		ArchitectureID: architecture.ID,
		Target:         &target,
		ResolveResult:  resolved,
	}, nil
}

func loadPolicy(svcCtx *svc.ServiceContext, arch update_models.UpdateArchitecture) (stableID, grayID, rollout uint, minVer string, forceFlag, active bool) {
	var policy update_models.UpdateReleasePolicy
	err := svcCtx.DB.Where("architecture_id = ? AND is_active = ?", arch.ID, true).First(&policy).Error
	if err == nil {
		return policy.StableVersionID, policy.GrayVersionID, policy.RolloutPercent, policy.MinVersion, policy.ForceUpdate, true
	}

	var latest update_models.UpdateVersion
	if err := svcCtx.DB.Where("architecture_id = ?", arch.ID).Order("created_at DESC").First(&latest).Error; err == nil {
		return latest.ID, 0, 0, "", false, true
	}
	return 0, 0, 0, "", false, false
}
