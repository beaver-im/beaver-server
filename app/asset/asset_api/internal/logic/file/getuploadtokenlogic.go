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

package logic

import (
	"context"
	"errors"
	"strings"
	"time"

	"beaver/app/asset/asset_api/internal/svc"
	"beaver/app/asset/asset_api/internal/types"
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

	secret := strings.TrimSpace(l.svcCtx.Config.Auth.Upload.AccessSecret)
	expire := l.svcCtx.Config.Auth.Upload.AccessExpire
	if secret == "" || expire <= 0 {
		return nil, errors.New("上传凭证配置不完整")
	}

	ttl := time.Duration(expire) * time.Second
	token, err := jwts.GenTokenTTL(jwts.JwtPayLoad{UserID: userID}, secret, ttl, jwts.AudienceUpload)
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "签发上传能力票失败", Data: map[string]interface{}{"err": err.Error()}})
		return nil, errors.New("签发上传能力票失败")
	}

	l.logger.Info(model.LogMsg{Text: "签发上传能力票成功", Data: map[string]interface{}{
		"caller":    caller,
		"expiresIn": int64(ttl.Seconds()),
	}})
	return &types.GetUploadTokenRes{UploadToken: token, ExpiresIn: int64(ttl.Seconds())}, nil
}
