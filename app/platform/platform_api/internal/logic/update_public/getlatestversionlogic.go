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

	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type GetLatestVersionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewGetLatestVersionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetLatestVersionLogic {
	return &GetLatestVersionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("get_latest_version", ctx),
	}
}

func (l *GetLatestVersionLogic) GetLatestVersion(req *types.GetLatestVersionReq) (*types.GetLatestVersionRes, error) {
	decision, err := ResolveUpdateDecision(l.ctx, l.svcCtx, l.logger,
		req.AppID, req.PlatformID, req.ArchID, req.DeviceID, req.Version)
	if err != nil {
		return nil, err
	}
	if decision == nil {
		return &types.GetLatestVersionRes{HasUpdate: false}, nil
	}

	target := decision.Target
	var pkg *types.InstallPackage
	if target.Package != nil {
		pkg = &types.InstallPackage{Type: target.Type}
		if target.Package.SelfHosted != nil {
			pkg.SelfHosted = &types.SelfHostedPackage{
				BlockMapUrl: target.Package.SelfHosted.BlockMapUrl,
				Sha512:      target.Package.SelfHosted.Sha512,
			}
		}
		if target.Package.Store != nil {
			pkg.Store = &types.StorePackage{}
		}
	}
	resp := &types.GetLatestVersionRes{
		HasUpdate:      true,
		ForceUpdate:    decision.ResolveResult.ForceUpdate,
		ArchitectureID: decision.ArchitectureID,
		Version:        target.Version,
		FileUrl:        target.FileUrl,
		Size:           target.Size,
		MD5:            target.Md5,
		Description:    target.Description,
		ReleaseNotes:   target.ReleaseNotes,
		Type:           target.Type,
		Package:        pkg,
	}

	l.logger.Info(model.LogMsg{
		Text: "检查更新",
		Data: map[string]interface{}{
			"appId":          req.AppID,
			"archId":         decision.ArchitectureID,
			"currentVersion": req.Version,
			"targetVersion":  target.Version,
			"type":           target.Type,
			"inGrayRollout":  decision.ResolveResult.InGrayRollout,
			"forceUpdate":    decision.ResolveResult.ForceUpdate,
		},
	})

	return resp, nil
}
