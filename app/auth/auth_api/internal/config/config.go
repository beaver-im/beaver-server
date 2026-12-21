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
	// S2S 入站机器票：Secret 是本服务签票密钥；Clients 是允许换票的调用方注册表
	// （网关/各登录服务凭 clientID+clientSecret 走 auth_public/v1/issue 换票）。
	S2S struct {
		Secret  string                     `json:",optional"`
		Clients map[string]s2s.ClientEntry `json:",optional"`
	}
}
