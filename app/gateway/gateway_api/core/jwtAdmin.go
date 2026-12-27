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
	"net/http"

	"beaver/utils/jwts"
)

// verifyAdminTicket 验后台管理员票：用 auth_api JWKS 公钥验 ES256 签名，
// 受众必须是 beaver:admin。该票只能进后台管理面（/beaver-backend/api/...）。
func (p Proxy) verifyAdminTicket(r *http.Request) (*jwts.CustomClaims, error) {
	return p.verifyTicket(r, jwts.AudienceAdmin)
}
