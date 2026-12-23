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
	"time"

	auth_models "beaver/app/account/account_models/auth"
	authcli "beaver/remote/auth"
	remotetype "beaver/types/remote/auth"
	"beaver/utils/device"
	"beaver/utils/jwts"

	"gorm.io/gorm"
)

// bindUserLogin 登录成功：S2S 调 auth 唯一签发口（签票 + 会话注册原子完成），再更新设备表。
//
// 本服务不持有任何外部票密钥，不生成 sid，也不在本域维护会话 key；
// tokenExpireSeconds 单位为秒，与票面 exp 和 auth 会话 TTL 一致。
func bindUserLogin(
	ctx context.Context,
	db *gorm.DB,
	userID, nickName, deviceID, clientIP string,
	client device.ClientIdentity,
	tokenExpireSeconds int,
) (token string, err error) {
	if client.Slot == "" || !device.ValidMode(client.Mode) {
		return "", errors.New("不支持的设备类型")
	}
	res, err := authcli.IssueTicketApi(ctx, remotetype.IssueTicketReq{
		Audience: jwts.AudienceUser,
		UserID:   userID,
		NickName: nickName,
		DeviceID: deviceID,
		Group:    client.Slot,
		TTL:      int64(tokenExpireSeconds),
	})
	if err != nil || res.Token == "" {
		return "", errors.New("签发用户票失败")
	}

	_ = device.UpsertOnLogin(db, userID, deviceID, client.Profile, clientIP)
	return res.Token, nil
}

func touchCredentialLogin(db *gorm.DB, userID string) {
	var credential auth_models.AuthCredentialModel
	if db.Take(&credential, "user_id = ?", userID).Error != nil {
		return
	}
	now := time.Now()
	credential.LastLoginAt = &now
	credential.LoginCount++
	_ = db.Save(&credential).Error
}