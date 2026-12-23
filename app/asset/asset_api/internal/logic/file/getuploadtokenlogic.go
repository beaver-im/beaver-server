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
	"errors"
	"fmt"
	"strings"

	"beaver/app/asset/asset_api/internal/svc"
	"beaver/app/asset/asset_api/internal/types"
	authcli "beaver/remote/auth"
	remotetype "beaver/types/remote/auth"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/jwts"
	"beaver/utils/s2s"
)

type GetUploadTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 平台 BFF 经 S2S 代领短时上传能力票：调用方由 JwtS2s 验签确定，不再传静态秘钥。
func NewGetUploadTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUploadTokenLogic {
	return &GetUploadTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("GetUploadToken", ctx),
	}
}

func (l *GetUploadTokenLogic) GetUploadToken(req *types.GetUploadTokenReq) (*types.GetUploadTokenRes, error) {
	caller := strings.TrimSpace(s2s.PrincipalFromContext(l.ctx))
	if caller == "" {
		return nil, errors.New("缺少机器调用方身份")
	}
	userID := strings.TrimSpace(req.UserID)
	if userID == "" {
		return nil, errors.New("缺少上传用户身份")
	}

	expire := l.svcCtx.Config.Auth.Upload.AccessExpire
	if expire <= 0 {
		return nil, errors.New("上传凭证有效期未配置")
	}

	res, err := authcli.IssueTicketApi(l.ctx, remotetype.IssueTicketReq{
		Audience: jwts.AudienceUpload,
		UserID:   userID,
		TTL:      int64(expire),
	})
	if err != nil || res.Token == "" {
		l.logger.Error(model.LogMsg{Text: "签发上传能力票失败", Data: map[string]interface{}{"err": fmt.Sprint(err)}})
		return nil, errors.New("签发上传能力票失败")
	}
	token := res.Token

	l.logger.Info(model.LogMsg{Text: "签发上传能力票成功", Data: map[string]interface{}{
		"caller":    caller,
		"expiresIn": int64(expire),
	}})
	return &types.GetUploadTokenRes{UploadToken: token, ExpiresIn: int64(expire)}, nil
}
