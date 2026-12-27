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

package device

import (
	"net/http"
	"strings"
)

const slotUnknown = "unknown"

const (
	HeaderDeviceID = "deviceId"
	HeaderMode     = "deviceMode"
	HeaderOS       = "deviceOs"
)

// ClientIdentity 北向公参：deviceId + deviceMode + deviceOs
type ClientIdentity struct {
	DeviceID string
	Mode     string
	DeviceOS string
	Slot     string // 互踢槽位，与 Mode 相同
	Profile  UAProfile
}

// ReadDeviceID 读取 deviceId；H5 WebSocket 可 fallback query deviceId
func ReadDeviceID(r *http.Request) string {
	if id := strings.TrimSpace(r.Header.Get(HeaderDeviceID)); id != "" {
		return id
	}
	return strings.TrimSpace(r.URL.Query().Get("deviceId"))
}

// ParseClient 从北向请求解析客户端公参
func ParseClient(r *http.Request) ClientIdentity {
	deviceID := ReadDeviceID(r)
	mode := strings.TrimSpace(r.Header.Get(HeaderMode))
	osType := strings.TrimSpace(r.Header.Get(HeaderOS))

	slot := slotUnknown
	if ValidMode(mode) {
		slot = mode
	}

	profile := UAProfile{
		PreciseType: osType,
		DeviceGroup: slot,
	}
	profile = EnrichProfileFromBeaverUA(profile, r.Header.Get("User-Agent"))

	return ClientIdentity{
		DeviceID: deviceID,
		Mode:     mode,
		DeviceOS: osType,
		Slot:     slot,
		Profile:  profile,
	}
}

// ValidClient 登录校 deviceId + deviceMode + deviceOs
func ValidClient(id ClientIdentity) bool {
	if !IsValidDeviceID(id.DeviceID) {
		return false
	}
	if !ValidMode(id.Mode) || id.Slot != id.Mode {
		return false
	}
	if !ValidOS(id.DeviceOS) {
		return false
	}
	return true
}