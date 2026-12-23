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

	"beaver/app/account/account_api/internal/svc"
	"beaver/app/account/account_api/internal/types"
	accttypes "beaver/app/account/account_rpc/pb"
	authcli "beaver/remote/auth"
	remotetype "beaver/types/remote/auth"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/jwts"
)

// ResetUserPasswordLogic 重置指定用户密码（无需旧密码）
//
// 薄转发：HTTP 出入参与同域 RPC 的 proto 类型字段名一致，用 convert 做一次
// JSON 往返即可，不在这里复制业务规则（规则在 account_rpc 里）。
type ResetUserPasswordLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// NewResetUserPasswordLogic 构造 logic。
func NewResetUserPasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetUserPasswordLogic {
	return &ResetUserPasswordLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("reset_user_password", ctx),
	}
}

// ResetUserPassword 重置指定用户密码（无需旧密码）
func (l *ResetUserPasswordLogic) ResetUserPassword(req *types.ResetUserPasswordReq) (*types.ResetUserPasswordRes, error) {
	rpcReq := &accttypes.ResetPasswordReq{UserId: req.UserID, NewPassword: req.NewPassword}
	rpcRes, err := l.svcCtx.AuthRpc.ResetPassword(l.ctx, rpcReq)
	if err != nil {
		return nil, err
	}
	// 重置密码后全端下线：作废该用户在 C 端平面的全部会话。
	if rpcRes.Success {
		if err := authcli.RevokeSessionApi(l.ctx, remotetype.RevokeSessionReq{
			Audience: jwts.AudienceUser,
			UserID:   req.UserID,
		}); err != nil {
			l.logger.Error(model.LogMsg{
				Text: "重置密码后作废会话失败",
				Data: map[string]any{"userId": req.UserID, "err": err.Error()},
			})
		}
	}
	return &types.ResetUserPasswordRes{Success: rpcRes.Success}, nil
}
