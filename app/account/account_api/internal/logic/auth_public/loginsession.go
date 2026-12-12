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
	"encoding/json"
	"errors"
	"fmt"
	"time"

	auth_models "beaver/app/account/account_models/auth"
	"beaver/utils/device"
	"beaver/utils/jwts"

	"github.com/go-redis/redis"
	"gorm.io/gorm"
)

// bindUserLogin 登录成功：JWT(deviceId) + Redis 槽位会话 + 设备表（仅在登录域调用）
func bindUserLogin(
	db *gorm.DB,
	rdb *redis.Client,
	userID, nickName, deviceID, clientIP string,
	client device.ClientIdentity,
	accessSecret string,
	tokenExpireHours int,
	extraSession map[string]interface{},
) (token string, err error) {
	if client.Slot == "" || !device.ValidMode(client.Mode) {
		return "", errors.New("不支持的设备类型")
	}
	token, err = jwts.GenToken(jwts.JwtPayLoad{
		NickName: nickName,
		UserID:   userID,
		DeviceID: deviceID,
	}, accessSecret, tokenExpireHours, jwts.AudienceUser)
	if err != nil {
		return "", errors.New("服务内部异常")
	}

	loginInfo := map[string]interface{}{
		"token":        token,
		"device_id":    deviceID,
		"device_type":  client.DeviceOS,
		"device_group": client.Slot,
		"login_time":   time.Now().Format("2006-01-02 15:04:05"),
	}
	for k, v := range extraSession {
		loginInfo[k] = v
	}
	payload, _ := json.Marshal(loginInfo)
	key := fmt.Sprintf("user_authentication_session:%s:%s", userID, client.Slot)
	if err = rdb.Set(key, string(payload), time.Duration(tokenExpireHours)*time.Hour).Err(); err != nil {
		return "", errors.New("服务内部异常")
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