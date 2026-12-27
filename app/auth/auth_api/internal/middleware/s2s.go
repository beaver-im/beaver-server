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

package middleware

import (
	"net/http"
	"strings"

	"beaver/app/auth/auth_api/internal/config"
	"beaver/utils/s2s"

	"github.com/zeromicro/go-zero/rest/httpx"
)

const bearerPrefix = "Bearer "

// S2sMiddleware 鉴权中心入站闸门：只认本团队 S2S 机器票（core:api），不接北向流量。
// 密钥未配置时 fail-closed，禁止 ${VAR} 未注入退化成放行。
type S2sMiddleware struct {
	secret string
}

func NewS2sMiddleware(c config.Config) *S2sMiddleware {
	return &S2sMiddleware{secret: c.S2S.Secret}
}

func (m *S2sMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.TrimSpace(m.secret) == "" {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]any{"code": 1, "msg": "鉴权中心 S2S 密钥未配置"})
			return
		}
		raw := strings.TrimSpace(r.Header.Get("Authorization"))
		if !strings.HasPrefix(raw, bearerPrefix) {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]any{"code": 1, "msg": "缺少 Bearer 令牌"})
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(raw, bearerPrefix))
		clientID, err := s2s.Verify(m.secret, s2s.AudienceCore, token)
		if err != nil {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]any{"code": 1, "msg": "调用方令牌校验失败"})
			return
		}
		r.Header.Del(s2s.HeaderClientID)
		r.Header.Set(s2s.HeaderClientID, clientID)
		next(w, r.WithContext(s2s.WithPrincipal(r.Context(), clientID)))
	}
}
