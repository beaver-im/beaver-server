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
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	Mysql struct {
		DataSource string
	}
	Redis struct {
		Addr     string
		Password string
		Db       int
	}
	// Auth 握手时用 User 槽位密钥复验用户票，只用 User 槽位。
	Auth commonconfig.AuthConfigs `json:",optional"`
	// RemoteProxy 唯一出站注册表：push_api 地址与 S2S Token凭据在此登记。
	RemoteProxy commonconfig.RemoteProxy `json:",optional"`
	// Assertion 北向：用 JWKS 验网关 ES256 断言（iss + kid），不是共享 HMAC。
	Assertion commonconfig.AssertionVerify `json:",optional"`
	// S2S 入站机器票：东西向本团队业务面共用一套凭据，票据受众统一 core:api。
	S2S struct {
		Secret string
	}
	Etcd          commonconfig.EtcdConf
	AdvertiseHost string // 注册到 etcd 的广播地址；留空时读 POD_IP，再退回监听 host
	GroupRpc      zrpc.RpcClientConf
	ChatRpc       zrpc.RpcClientConf
	RocketMQ      struct {
		Addr      string
		AccessKey string `json:",optional"`
		SecretKey string `json:",optional"`
	}
	InstanceID string `json:",optional"`
	WebSocket  struct {
		PongWait             int
		WriteWait            int
		PingPeriod           int
		MaxMessageSize       int
		AppHeartbeatInterval int
	}
}
