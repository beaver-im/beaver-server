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

package config

import (
	"beaver/commonconfig"
	"beaver/utils/s2s"

	"github.com/zeromicro/go-zero/rest"
)

// Config 鉴权中心：只持有会话 Redis，接受本团队 S2S 机器票（core:api）。
// 它是全局会话状态的唯一权威，不碰任何业务库，不接北向流量。
type Config struct {
	rest.RestConf
	Etcd commonconfig.EtcdConf
	Redis struct {
		Addr     string
		Password string
		Db       int
	}
	// S2S 入站机器票：Secret 是本服务验签密钥；Clients 是允许换票的调用方注册表
	// （网关/各登录服务凭 clientID+clientSecret 走 auth_public/v1/issue 换票）。
	S2S struct {
		Secret  string                     `json:",optional"`
		Clients map[string]s2s.ClientEntry `json:",optional"`
	}
	// 外部票签发私钥与授权表：全系统唯一一份私钥，只由 auth_api 持有；
	// 公钥经 JWKS 端点分发给依赖方。Issuers/MaxTTL 必配，缺失即 fail-fast。
	Ticket struct {
		KeyID          string
		Issuer         string `json:",optional"`
		PrivateKeyPEM  string `json:",optional"`
		PrivateKeyFile string `json:",optional"`
		// Issuers 签发授权表：S2S clientID -> 允许签发的 audience 列表。
		Issuers map[string][]string
		// MaxTTL 按受众限制票面有效期上限（秒），不接受调用方任意 TTL。
		MaxTTL map[string]int64
		// RotatingKeys 轮换窗口内仍有效的旧公钥（仅验签，不签发）。
		RotatingKeys []struct {
			KeyID          string
			PrivateKeyPEM  string `json:",optional"`
			PrivateKeyFile string `json:",optional"`
		} `json:",optional"`
	}
}
