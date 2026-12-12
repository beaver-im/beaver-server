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

package core

import (
	"errors"
	"net/http"
	"strings"

	"beaver/utils/device"
	"beaver/utils/jwts"
)

const beaverAPIPrefix = "/beaver/api/"

// enforceBeaverClient 北向设备闸门：登录类公开路由全量校公参；已登录 API 只校 deviceId 与 JWT 一致
func (p Proxy) enforceBeaverClient(r *http.Request, kind ticketKind, claims *jwts.CustomClaims) error {
	if !strings.HasPrefix(r.URL.Path, beaverAPIPrefix) {
		return nil
	}
	if err := device.RejectLegacyDeviceHeader(r); err != nil {
		return errors.New("终端头无效，请使用 device-id")
	}
	deviceID := device.ReadDeviceID(r)
	if deviceID != "" {
		r.Header.Set(device.HeaderDeviceID, deviceID)
	}
	if kind == ticketPublic {
		if !device.ValidClient(device.ParseClient(r)) {
			return errors.New("不支持的设备类型")
		}
		return nil
	}
	if !device.IsValidDeviceID(deviceID) {
		return errors.New("设备标识符无效")
	}
	if claims == nil || claims.DeviceID == "" || claims.DeviceID != deviceID {
		return errors.New("设备标识符不匹配")
	}
	return nil
}
