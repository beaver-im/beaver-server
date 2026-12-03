/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package applogic

import (
	"context"
	"errors"

	"beaver/app/platform/platform_models/update"
	"beaver/app/platform/platform_rpc/internal/svc"
	platform_rpc "beaver/app/platform/platform_rpc/pb"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

func (l *CreateVersionLogic) CreateVersion(in *platform_rpc.CreateVersionReq) (*platform_rpc.CreateVersionRes, error) {
	installMethod := update_models.InstallMethod(in.InstallMethod)
	if installMethod == "" {
		installMethod = update_models.InstallMethodSelfHosted
	}
	if installMethod != update_models.InstallMethodSelfHosted && installMethod != update_models.InstallMethodStore {
		return nil, status.Error(codes.InvalidArgument, "installMethod非法：仅支持self_hosted或store")
	}
	// 商店包可留空 fileUrl（可选填商店跳转链接），自托管包必须有下载地址。
	if installMethod == update_models.InstallMethodSelfHosted && in.FileUrl == "" {
		return nil, status.Error(codes.InvalidArgument, "fileUrl不能为空")
	}
	var arch update_models.UpdateArchitecture
	if err := l.svcCtx.DB.First(&arch, in.ArchitectureId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "架构不存在")
		}
		l.logger.Error(model.LogMsg{Text: "查询架构失败", Data: map[string]any{"architectureId": in.ArchitectureId, "err": err.Error()}})
		return nil, err
	}

	// 差异化配置整体缺省时存 nil，保持"未填写"语义；给了 Package 就聚合为一列。
	var pkg *update_models.InstallPackage
	if p := in.Package; p != nil {
		pkg = &update_models.InstallPackage{BlockMapUrl: p.BlockMapUrl}
	}

	version := update_models.UpdateVersion{
		ArchitectureID: uint(in.ArchitectureId),
		Version:        in.Version,
		FileUrl:        in.FileUrl,
		Description:    in.Description,
		ReleaseNotes:   in.ReleaseNotes,
		InstallMethod:  installMethod,
		Size:           in.Size,
		Sha512:         in.Sha512,
		Package:        pkg,
	}
	if err := l.svcCtx.DB.Create(&version).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "创建版本失败", Data: map[string]any{"architectureId": in.ArchitectureId, "version": in.Version, "err": err.Error()}})
		return nil, status.Error(codes.Internal, "创建版本失败")
	}

	l.logger.Info(model.LogMsg{Text: "创建版本成功", Data: map[string]interface{}{"versionId": version.ID, "version": in.Version}})

	return &platform_rpc.CreateVersionRes{VersionId: uint64(version.ID)}, nil
}
