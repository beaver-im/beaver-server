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
	"fmt"
	"strings"

	"beaver/app/account/account_api/internal/svc"
	"beaver/app/account/account_api/internal/types"
	accttypes "beaver/app/account/account_rpc/pb"
	usertypeconst "beaver/common/const/usertypeconst"
	"beaver/utils/authlock"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/device"
)

type EmailLoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewEmailLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EmailLoginLogic {
	return &EmailLoginLogic{
		ctx:    ctx,
		logger: beaverlog.New("email_login", ctx),
		svcCtx: svcCtx,
	}
}

func (l *EmailLoginLogic) EmailLogin(req *types.EmailLoginReq, client device.ClientIdentity) (*types.EmailLoginRes, error) {
	if err := l.verifyEmailCode(req.Email, req.Code, "login"); err != nil {
		return nil, err
	}

	searchRes, err := l.svcCtx.UserRpc.SearchUser(l.ctx, &accttypes.SearchUserReq{
		Keyword: req.Email,
		Type:    "email",
	})
	var userInfo *accttypes.UserInfo
	if err != nil {
		userInfo, err = l.createUserByEmail(req.Email)
		if err != nil {
			return nil, errors.New("用户注册失败")
		}
	} else {
		userInfo = searchRes.UserInfo
	}

	token, err := bindUserLogin(
		l.svcCtx.DB, l.svcCtx.Redis,
		userInfo.UserId, userInfo.NickName, req.DeviceID, req.ClientIP, client,
		l.svcCtx.Config.Auth.User.AccessSecret, l.svcCtx.Config.Auth.User.AccessExpire,
		nil,
	)
	if err != nil {
		return nil, err
	}
	touchCredentialLogin(l.svcCtx.DB, userInfo.UserId)

	l.logger.Info(model.LogMsg{
		Text: "邮箱验证码登录成功",
		Data: map[string]interface{}{
			"userId":      userInfo.UserId,
			"deviceGroup": client.Slot,
		},
	})

	return &types.EmailLoginRes{Token: token, UserID: userInfo.UserId}, nil
}

func (l *EmailLoginLogic) createUserByEmail(email string) (*accttypes.UserInfo, error) {
	nickName := fmt.Sprintf("用户%s", email[:strings.Index(email, "@")])
	createRes, err := l.svcCtx.UserRpc.UserCreate(l.ctx, &accttypes.UserCreateReq{
		Email:    email,
		NickName: nickName,
		Source:   2,
		UserType: int32(usertypeconst.UserTypeNormal),
	})
	if err != nil {
		return nil, err
	}
	infoRes, err := l.svcCtx.UserRpc.UserInfo(l.ctx, &accttypes.UserInfoReq{UserID: createRes.UserID})
	if err != nil || infoRes.UserInfo == nil {
		return nil, errors.New("用户注册失败")
	}
	return infoRes.UserInfo, nil
}

func (l *EmailLoginLogic) verifyEmailCode(email, code, codeType string) error {
	codeKey := fmt.Sprintf("email_code_%s_%s", email, codeType)
	return authlock.VerifyStoredCode(l.ctx, l.svcCtx.Redis, codeKey, codeType, email, code)
}