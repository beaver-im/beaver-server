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

package device

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-redis/redis"
)

// FindLoginSession 按 user + deviceId 查找活跃登录会话（不依赖每次请求带 mode）
func FindLoginSession(rdb *redis.Client, userID, deviceID string) (slot string, session map[string]interface{}, err error) {
	if rdb == nil || userID == "" || !IsValidDeviceID(deviceID) {
		return "", nil, errors.New("登录已过期或在其他设备登录")
	}
	for _, s := range KickSlots() {
		key := fmt.Sprintf("user_authentication_session:%s:%s", userID, s)
		val, err := rdb.Get(key).Result()
		if err != nil {
			continue
		}
		var info map[string]interface{}
		if json.Unmarshal([]byte(val), &info) != nil {
			continue
		}
		stored, _ := info["device_id"].(string)
		if stored == deviceID {
			return s, info, nil
		}
	}
	return "", nil, errors.New("登录已过期或在其他设备登录")
}