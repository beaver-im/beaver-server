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
	"bytes"
	"context"
	"fmt"

	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	update_models "beaver/app/platform/platform_models/update"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"gopkg.in/yaml.v3"
)

type GetLatestYmlLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// NewGetLatestYmlLogic electron-updater 动态 latest.yml；无更新由 handler 转成 404。
func NewGetLatestYmlLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetLatestYmlLogic {
	return &GetLatestYmlLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("get_latest_yml", ctx),
	}
}

type latestYmlFile struct {
	URL         string `yaml:"url"`
	Sha512      string `yaml:"sha512,omitempty"`
	Size        int64  `yaml:"size"`
	BlockMapURL string `yaml:"blockMapUrl,omitempty"`
}

type latestYml struct {
	Version      string          `yaml:"version"`
	Files        []latestYmlFile `yaml:"files"`
	ReleaseNotes string          `yaml:"releaseNotes"`
}

// GetLatestYml 返回 latest.yml 文本；空字符串表示无更新，由 handler 映射为 404。
func (l *GetLatestYmlLogic) GetLatestYml(req *types.GetLatestYmlReq) (string, error) {
	decision, err := ResolveUpdateDecision(l.ctx, l.svcCtx, l.logger,
		req.AppID, req.PlatformID, req.ArchID, req.DeviceID, req.Version)
	if err != nil {
		return "", err
	}
	if decision == nil {
		return "", nil
	}

	target := decision.Target
	// 桌面端不消费商店包；商店安装方式走应用商店自己的更新机制。
	if target.Type == update_models.UpdateTypeStore {
		return "", nil
	}
	// 自托管包缺下载地址时无法产出可用 feed，按无更新处理。
	if target.FileUrl == "" {
		l.logger.Warn(model.LogMsg{Text: "自托管版本缺下载地址", Data: map[string]any{
			"appId": req.AppID, "archId": decision.ArchitectureID, "versionId": target.ID,
		}})
		return "", nil
	}

	// 包大小与 MD5 是本表一等字段；blockMapUrl 与 sha512 是 electron-updater 的契约字段，
	// 属于自己升级的差异化配置。
	var selfHosted update_models.SelfHostedPackage
	if target.Package != nil && target.Package.SelfHosted != nil {
		selfHosted = *target.Package.SelfHosted
	}

	doc := latestYml{
		Version: target.Version,
		Files: []latestYmlFile{{
			URL:         target.FileUrl,
			Sha512:      selfHosted.Sha512,
			Size:        target.Size,
			BlockMapURL: selfHosted.BlockMapUrl,
		}},
		ReleaseNotes: target.ReleaseNotes,
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return "", fmt.Errorf("序列化latest.yml失败: %w", err)
	}
	if err := enc.Close(); err != nil {
		return "", fmt.Errorf("关闭latest.yml编码器失败: %w", err)
	}

	l.logger.Info(model.LogMsg{Text: "生成latest.yml", Data: map[string]any{
		"appId": req.AppID, "archId": decision.ArchitectureID,
		"targetVersion": target.Version, "type": target.Type,
	}})

	return buf.String(), nil
}
