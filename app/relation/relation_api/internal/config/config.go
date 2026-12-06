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
 */

package config

import (
	"beaver/commonconfig"
	"beaver/utils/s2s"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	Mysql struct {
		DataSource string
	}
	Etcd          commonconfig.EtcdConf
	AdvertiseHost string // 注册到 etcd 的广播地址；留空时读 POD_IP，再退回监听 host
	Redis         struct {
		Addr     string
		Password string
		Db       int
	}
	Domain          string
	UserRpc         zrpc.RpcClientConf
	RelationRpc     zrpc.RpcClientConf // relation_rpc（friend+group 同进程，etcd relationrpc.rpc）
	ChatRpc         zrpc.RpcClientConf
	NotificationRpc zrpc.RpcClientConf
	// RemoteProxy 唯一出站注册表：本仓出站到其它团队走各自标准 HTTP 契约 + 机器票 Bearer；
	// 外仓打 A 主体（Beaver）统一走 gateway_api 的 /beaver/api/... 标准契约，业务能力只有这一套 HTTP 契约；
	// 本仓出站不使用任何 /internal/* 私有端点，只走对端标准 .api 路径。
	RemoteProxy commonconfig.RemoteProxy `json:",optional"`
	// Auth 用户 JWT 签名密钥，本服务独立签发并校验用户票：
	// 本服务独立验用户票，不信任任何外部直接塞进来的 Beaver-User-Id。
	// Assertion 北向：用 JWKS 验网关 ES256 断言（iss + kid），不是共享 HMAC。
	Assertion commonconfig.AssertionVerify `json:",optional"`
	// S2S 入站机器票：东西向队间调用与本服务共用同一套路由，凭据受众统一 core:api。
	S2S struct {
		Secret  string                     `json:",optional"`
		Clients map[string]s2s.ClientEntry `json:",optional"`
	}
}
