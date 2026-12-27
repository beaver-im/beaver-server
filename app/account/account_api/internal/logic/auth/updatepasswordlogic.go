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

	"beaver/app/account/account_api/internal/svc"
	"beaver/app/account/account_api/internal/types"
	auth_models "beaver/app/account/account_models/auth"
	authcli "beaver/remote/auth"
	remotetype "beaver/types/remote/auth"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/jwts"
	"beaver/utils/pwd"
)

type UpdatePasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewUpdatePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePasswordLogic {
	return &UpdatePasswordLogic{
		ctx:    ctx,
		logger: beaverlog.New("update_password", ctx),
		svcCtx: svcCtx,
	}
}

func (l *UpdatePasswordLogic) UpdatePassword(req *types.UpdatePasswordReq) (*types.UpdatePasswordRes, error) {
	if req.UserID == "" {
		return nil, errors.New("用户ID不能为空")
	}
	if req.OldPassword == "" || req.NewPassword == "" {
		return nil, errors.New("旧密码和新密码不能为空")
	}
	if len(req.NewPassword) < 6 {
		return nil, errors.New("新密码长度不能少于6位")
	}

	var credential auth_models.AuthCredentialModel
	if err := l.svcCtx.DB.Take(&credential, "user_id = ?", req.UserID).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询用户凭证失败",
			Data: map[string]any{"userId": req.UserID, "err": err.Error()},
		})
		return nil, errors.New("用户凭证不存在")
	}

	if !pwd.CheckPad(credential.Password, req.OldPassword) {
		l.logger.Warn(model.LogMsg{
			Text: "旧密码错误",
			Data: map[string]any{"userId": req.UserID},
		})
		return nil, errors.New("旧密码错误")
	}

	hash, err := pwd.HahPwd(req.NewPassword)
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "密码哈希失败", Data: map[string]any{"userId": req.UserID, "err": err.Error()}})
		return nil, errors.New("密码处理失败")
	}
	credential.Password = hash
	if err := l.svcCtx.DB.Save(&credential).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "更新密码失败",
			Data: map[string]any{"userId": req.UserID, "err": err.Error()},
		})
		return nil, errors.New("更新密码失败")
	}

	// 改密后全端下线：作废该用户在 C 端平面的全部会话。
	if err := authcli.RevokeSessionApi(l.ctx, remotetype.RevokeSessionReq{
		Audience: jwts.AudienceUser,
		UserID:   req.UserID,
	}); err != nil {
		l.logger.Error(model.LogMsg{
			Text: "改密后作废会话失败",
			Data: map[string]any{"userId": req.UserID, "err": err.Error()},
		})
		return nil, err
	}

	l.logger.Info(model.LogMsg{
		Text: "密码修改成功",
		Data: map[string]interface{}{"userId": req.UserID},
	})
	return &types.UpdatePasswordRes{}, nil
}
