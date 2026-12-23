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
	"fmt"

	"beaver/app/account/account_api/internal/svc"
	"beaver/app/account/account_api/internal/types"
	auth_models "beaver/app/account/account_models/auth"
	accttypes "beaver/app/account/account_rpc/pb"
	authcli "beaver/remote/auth"
	remotetype "beaver/types/remote/auth"
	"beaver/utils/authlock"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/jwts"
	"beaver/utils/pwd"
)

type ResetPasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewResetPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetPasswordLogic {
	return &ResetPasswordLogic{
		ctx:    ctx,
		logger: beaverlog.New("reset_password", ctx),
		svcCtx: svcCtx,
	}
}

func (l *ResetPasswordLogic) ResetPassword(req *types.ResetPasswordReq) (*types.ResetPasswordRes, error) {
	searchRes, err := l.svcCtx.UserRpc.SearchUser(l.ctx, &accttypes.SearchUserReq{
		Keyword: req.Email,
		Type:    "email",
	})
	if err != nil {
		return nil, fmt.Errorf("用户不存在")
	}

	if err = l.verifyEmailCode(req.Email, req.Code, "reset_password"); err != nil {
		return nil, err
	}

	var credential auth_models.AuthCredentialModel
	if err := l.svcCtx.DB.Take(&credential, "user_id = ?", searchRes.UserInfo.UserId).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询用户凭证失败",
			Data: map[string]any{"userId": searchRes.UserInfo.UserId, "err": err.Error()},
		})
		return nil, fmt.Errorf("重置密码失败")
	}
	hash, err := pwd.HahPwd(req.Password)
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "密码哈希失败", Data: map[string]any{"userId": searchRes.UserInfo.UserId, "err": err.Error()}})
		return nil, fmt.Errorf("重置密码失败")
	}
	credential.Password = hash
	if err := l.svcCtx.DB.Save(&credential).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "重置密码失败",
			Data: map[string]any{"userId": searchRes.UserInfo.UserId, "err": err.Error()},
		})
		return nil, fmt.Errorf("重置密码失败")
	}

	// 重置密码后全端下线：作废该用户在 C 端平面的全部会话。
	if err := authcli.RevokeSessionApi(l.ctx, remotetype.RevokeSessionReq{
		Audience: jwts.AudienceUser,
		UserID:   searchRes.UserInfo.UserId,
	}); err != nil {
		l.logger.Error(model.LogMsg{
			Text: "重置密码后作废会话失败",
			Data: map[string]any{"userId": searchRes.UserInfo.UserId, "err": err.Error()},
		})
		return nil, fmt.Errorf("重置密码失败")
	}

	l.logger.Info(model.LogMsg{
		Text: "密码重置成功",
		Data: map[string]any{"userId": searchRes.UserInfo.UserId},
	})
	return &types.ResetPasswordRes{}, nil
}

func (l *ResetPasswordLogic) verifyEmailCode(email, code, codeType string) error {
	codeKey := fmt.Sprintf("email_code_%s_%s", email, codeType)
	return authlock.VerifyStoredCode(l.ctx, l.svcCtx.Redis, codeKey, codeType, email, code)
}
