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
	"time"

	auth_models "beaver/app/account/account_models/auth"
	authcli "beaver/remote/auth"
	remotetype "beaver/types/remote/auth"
	"beaver/utils/device"
	"beaver/utils/jwts"

	"github.com/go-redis/redis"
	"gorm.io/gorm"
)

// bindUserLogin 登录成功：JWT(deviceId+sid) + 设备表 + 鉴权中心注册会话（仅在登录域调用）。
//
// sid 是会话唯一标识：网关验签后凭它查鉴权中心，重新登录/登出/踢设备/改密后旧 token 立即失效。
// 会话真源唯一：鉴权中心。设备槽位、deviceId 全部随会话注册带上，不再维护本域会话 key。
// tokenExpireSeconds 单位为秒，与 JWT 的 exp 和会话 TTL 一致。
func bindUserLogin(
	db *gorm.DB,
	rdb *redis.Client,
	userID, nickName, deviceID, clientIP string,
	client device.ClientIdentity,
	accessSecret string,
	tokenExpireSeconds int,
	extraSession map[string]interface{},
) (token string, err error) {
	if client.Slot == "" || !device.ValidMode(client.Mode) {
		return "", errors.New("不支持的设备类型")
	}
	sid := jwts.NewSID()
	token, err = jwts.GenToken(jwts.JwtPayLoad{
		NickName: nickName,
		UserID:   userID,
		DeviceID: deviceID,
		SID:      sid,
	}, accessSecret, tokenExpireSeconds, jwts.AudienceUser)
	if err != nil {
		return "", errors.New("服务内部异常")
	}

	// 注册到鉴权中心：同一 (user, slot) 的旧 sid 当场覆盖，旧 token 立即失效。
	if err = authcli.RegisterSessionApi(context.Background(), remotetype.RegisterSessionReq{
		SID:      sid,
		Audience: jwts.AudienceUser,
		UserID:   userID,
		DeviceID: deviceID,
		Group:    client.Slot,
		TTL:      int64(tokenExpireSeconds),
	}); err != nil {
		return "", errors.New("注册会话失败")
	}

	_ = device.UpsertOnLogin(db, userID, deviceID, client.Profile, clientIP)
	return token, nil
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