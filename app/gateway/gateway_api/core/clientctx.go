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

package core

import (
	"errors"
	"net/http"
	"strings"

	"beaver/utils/device"
	"beaver/utils/jwts"
)

const beaverAPIPrefix = "/beaver/api/"

// enforceBeaverClient 北向设备闸门（仅已登录 API）：
//   - 公开面（PublicPatterns 命中）不做任何公参校验，只剥离伪造身份头后直转，
//     由业务自身校验（如登录 ParseLoginClient）；公开文件预览、更新包下载由浏览器或更新器直接 GET，无法携带自定义头。
//   - 已登录 API 校验 deviceId 合法且与 JWT 声明一致。
func (p Proxy) enforceBeaverClient(r *http.Request, kind ticketKind, claims *jwts.CustomClaims) error {
	if kind == ticketPublic || !strings.HasPrefix(r.URL.Path, beaverAPIPrefix) {
		return nil
	}
	deviceID := device.ReadDeviceID(r)
	if deviceID != "" {
		r.Header.Set(device.HeaderDeviceID, deviceID)
	}
	if !device.IsValidDeviceID(deviceID) {
		return errors.New("设备标识符无效")
	}
	if claims == nil || claims.DeviceID == "" || claims.DeviceID != deviceID {
		return errors.New("设备标识符不匹配")
	}
	return nil
}
