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

package logic

import (
	"context"

	"beaver/app/asset/asset_api/internal/handler/common"
	"beaver/app/asset/asset_api/internal/svc"
	"beaver/app/asset/asset_api/internal/types"
	assettypes "beaver/app/asset/asset_rpc/pb"
	beaverlog "beaver/utils/beaverlog"
)

type FileByMd5Logic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 队间：按MD5取文件
func NewFileByMd5Logic(ctx context.Context, svcCtx *svc.ServiceContext) *FileByMd5Logic {
	return &FileByMd5Logic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("FileByMd5", ctx),
	}
}

// FileByMd5 只做协议转换，业务规则全部留在 asset_rpc。
func (l *FileByMd5Logic) FileByMd5(req *types.GetFileByMd5Req) (resp *types.GetFileByMd5Res, err error) {
	rpcReq := &assettypes.GetFileByMd5Req{Md5: req.Md5}
	rpcRes, err := l.svcCtx.FileRpc.GetFileByMd5(l.ctx, rpcReq)
	if err != nil {
		return nil, err
	}
	// 查重未命中：asset_rpc 返回空 File（刻意不当 gRPC 错误），这里不能解引用，
	// 否则 panic 成 500 空响应；按契约回空 File，调用方据此走「未命中→继续上传」。
	if rpcRes.File == nil {
		return &types.GetFileByMd5Res{}, nil
	}
	return &types.GetFileByMd5Res{File: &types.FileItem{ID: rpcRes.File.Id, FileKey: rpcRes.File.FileKey, OriginalName: rpcRes.File.OriginalName, Size: rpcRes.File.Size, Path: rpcRes.File.Path, Md5: rpcRes.File.Md5, Type: rpcRes.File.Type, Source: rpcRes.File.Source, Url: common.BuildFileURL(l.svcCtx, rpcRes.File.Source, rpcRes.File.Path, rpcRes.File.FileKey), CreatedAt: rpcRes.File.CreatedAt, UpdatedAt: rpcRes.File.UpdatedAt}}, nil
}
