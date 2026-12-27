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

package authlogic

import (
	"context"
	"errors"

	auth_models "beaver/app/account/account_models/auth"
	"beaver/app/account/account_rpc/internal/svc"
	"beaver/app/account/account_rpc/pb"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/pwd"
)

type CreateCredentialLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewCreateCredentialLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCredentialLogic {
	return &CreateCredentialLogic{
		ctx:    ctx,
		logger: beaverlog.New("create_credential", ctx),
		svcCtx: svcCtx,
	}
}

func (l *CreateCredentialLogic) CreateCredential(in *pb.CreateCredentialReq) (*pb.CreateCredentialRes, error) {
	if in.UserId == "" {
		return nil, errors.New("用户ID不能为空")
	}
	if in.Password == "" {
		return nil, errors.New("密码不能为空")
	}

	var credential auth_models.AuthCredentialModel
	err := l.svcCtx.DB.Take(&credential, "user_id = ?", in.UserId).Error
	if err == nil {
		l.logger.Warn(model.LogMsg{
			Text: "用户凭证已存在",
			Data: map[string]any{"userId": in.UserId},
		})
		return nil, errors.New("用户凭证已存在")
	}

	hash, err := pwd.HahPwd(in.Password)
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "密码哈希失败", Data: map[string]any{"userId": in.UserId, "err": err.Error()}})
		return nil, errors.New("密码处理失败")
	}

	credential = auth_models.AuthCredentialModel{
		UserID:   in.UserId,
		Password: hash,
	}

	err = l.svcCtx.DB.Create(&credential).Error
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "创建用户凭证失败",
			Data: map[string]any{"userId": in.UserId, "err": err.Error()},
		})
		return nil, errors.New("创建用户凭证失败")
	}

	l.logger.Info(model.LogMsg{
		Text: "用户凭证创建成功",
		Data: map[string]any{"userId": in.UserId},
	})

	return &pb.CreateCredentialRes{Success: true}, nil
}
