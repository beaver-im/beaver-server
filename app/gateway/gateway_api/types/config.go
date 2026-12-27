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

package types

import (
	"beaver/commonconfig"

	"github.com/zeromicro/go-zero/core/logx"
)

// Config 网关负责：验外部票 → 写可信身份头 → 签网关身份断言 → 转发。
// 业务用 JWKS 验网关公钥（北向）或本团队 S2S.Secret（东西向）；网关不持有任何团队签发密钥。
type Config struct {
	Name          string
	Addr          string `json:",optional"`
	Etcd commonconfig.EtcdConf
	// ServiceAlias URL 前缀 → 实际服务名（服务合并后按旧前缀路由到合并服务）。
	ServiceAlias map[string]string `json:",optional"`
	Log          logx.LogConf
	Limit        LimitConfig

	// TicketVerify 外部票公钥（auth_api JWKS）：网关用它验用户/开发者/管理员票，不持签发密钥。
	TicketVerify struct {
		Issuer     string `json:",optional"`
		JWKS       string `json:",optional"`
		JWKSFile   string `json:",optional"`
		JWKSURL    string `json:",optional"`
		RefreshSec int    `json:",optional"`
	} `json:",optional"`
	Assertion      AssertionConfig          `json:",optional"`
	PublicPatterns       []string   `json:",optional"`
	AuthRules            []AuthRule `json:",optional"`
	// RemoteProxy 出站端点注册表：auth 指向鉴权中心，验签后强制查会话。
	RemoteProxy commonconfig.RemoteProxy `json:",optional"`
}

// AuthRule 一条鉴权平面规则：路径正则 → 外部票类型（beaver/open/admin/public）。
type AuthRule struct {
	Pattern string `json:",optional"`
	Ticket  string `json:",optional"`
}

// AssertionConfig 网关北向身份断言（ES256）签发配置。
// 私钥只在网关（PrivateKeyFile 优先，其次 PrivateKeyPEM）；JWT 头带 KeyID，下游按 JWKS 选公钥。
// Audiences 按路径选 aud，与各团队 S2S.Secret 无关。
type AssertionConfig struct {
	KeyID           string            `json:",optional"`
	PrivateKeyFile  string            `json:",optional"`
	PrivateKeyPEM   string            `json:",optional"`
	Issuer          string            `json:",optional"`
	ClientID        string            `json:",optional"`
	TTLSeconds      int               `json:",optional"`
	DefaultAudience string            `json:",optional"`
	Audiences       map[string]string `json:",optional"`
}

type LimitConfig struct {
	Enable bool    `json:",default=false"`
	Rate   float64 `json:",default=100"`
	Burst  int     `json:",default=200"`
}
