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

package asset

import (
	"context"
	"errors"
	"strings"

	"beaver/app/account/account_api/internal/svc"
	"beaver/app/account/account_api/internal/types"
	assetremote "beaver/remote/asset"
	assettype "beaver/types/remote/asset"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type GetUploadTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 主站 C 端：代领 asset 上传能力票
func NewGetUploadTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUploadTokenLogic {
	return &GetUploadTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("GetUploadToken", ctx),
	}
}

func (l *GetUploadTokenLogic) GetUploadToken(req *types.GetUploadTokenReq) (*types.GetUploadTokenRes, error) {
	userID := strings.TrimSpace(req.UserID)
	if userID == "" {
		return nil, errors.New("缺少用户身份")
	}

	res, err := assetremote.Post[assettype.GetUploadTokenRes](
		l.ctx,
		"/beaver/api/asset/file/v1/upload_token",
		nil,
		assettype.GetUploadTokenReq{UserID: userID},
	)
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "向 asset 换取上传能力票失败", Data: map[string]interface{}{"err": err.Error()}})
		return nil, err
	}
	if res == nil || strings.TrimSpace(res.UploadToken) == "" {
		return nil, errors.New("asset 未返回上传能力票")
	}

	l.logger.Info(model.LogMsg{Text: "代领上传能力票成功", Data: map[string]interface{}{"expiresIn": res.ExpiresIn}})
	return &types.GetUploadTokenRes{UploadToken: res.UploadToken, ExpiresIn: res.ExpiresIn}, nil
}