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

package auth

import (
	"errors"
	"net/http"
	"strings"

	"beaver/utils/device"

	"github.com/go-redis/redis"
)

const headerUserID = "Beaver-User-Id"

// VerifyNorthboundWs 北向 WS：信网关身份头 + deviceId 对齐登录会话（无需每次带 mode/os）
func VerifyNorthboundWs(r *http.Request, queryUserID string, rdb *redis.Client) (trustedUserID string, id device.ClientIdentity, err error) {
	uid := strings.TrimSpace(r.Header.Get(headerUserID))
	if uid == "" {
		return "", id, errors.New("未登录")
	}
	q := strings.TrimSpace(queryUserID)
	if q != "" && q != uid {
		return "", id, errors.New("用户标识不匹配")
	}

	deviceID := device.ReadDeviceID(r)
	if !device.IsValidDeviceID(deviceID) {
		return "", id, errors.New("设备标识符无效")
	}

	slot, _, err := device.FindLoginSession(rdb, uid, deviceID)
	if err != nil {
		return "", id, err
	}

	id = device.ClientIdentity{
		DeviceID: deviceID,
		Slot:     slot,
		Mode:     slot,
		DeviceOS: strings.TrimSpace(r.Header.Get(device.HeaderOS)),
	}
	return uid, id, nil
}