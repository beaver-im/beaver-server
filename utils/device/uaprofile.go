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
	"net/url"
	"strings"
)

// UAProfile 登录落库用设备档案（形态/Os 来自 Beaver 头，展示字段可再由 UA 补全）
type UAProfile struct {
	PreciseType string // 宿主 Os，与 deviceOs 一致
	DeviceGroup string // 互踢形态，与 deviceMode 一致
	Model       string
	OsVersion   string
	DisplayName string
	DeviceInfo  string
}

// EnrichProfileFromBeaverUA 解析 BeaverMobile/BeaverDesktop UA 中的 model/os/name 令牌，仅补展示字段，不参与鉴权
func EnrichProfileFromBeaverUA(p UAProfile, userAgent string) UAProfile {
	ua := strings.TrimSpace(userAgent)
	if ua == "" || !strings.Contains(ua, "Beaver") {
		return p
	}
	if p.Model == "" {
		p.Model = parseUAToken(ua, "model")
	}
	if p.OsVersion == "" {
		p.OsVersion = parseUAToken(ua, "os")
	}
	if p.DisplayName == "" {
		p.DisplayName = parseUAToken(ua, "name")
	}
	return p
}

func parseUAToken(userAgent, key string) string {
	prefix := key + "/"
	idx := strings.Index(userAgent, prefix)
	if idx < 0 {
		return ""
	}
	rest := userAgent[idx+len(prefix):]
	end := strings.IndexAny(rest, " )")
	raw := rest
	if end >= 0 {
		raw = rest[:end]
	}
	decoded, _ := url.QueryUnescape(strings.TrimSpace(raw))
	return decoded
}