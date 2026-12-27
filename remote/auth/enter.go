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

// Package auth 本仓 → 鉴权中心（auth_api）的 S2S 出站客户端。
//
// 结构对齐 remote/asset：Init 灌入凭据并把域名写入 commonconfig.AuthUrl；调用方只持
// clientID/clientSecret，不持有签名密钥；换票走 auth_api 自带的
// POST /beaver/api/auth/auth_public/v1/issue（client_credentials），缓存挂在 client 上。
// 业务侧直接调包函数 RegisterSessionApi / VerifySessionApi / RevokeSessionApi，
// 不在 logic 里拼 URL 或取票。
//
// Req/Res 放 types/remote/auth，本包不依赖 auth_api 模块。
package auth

import (
	"sync"
	"time"
)

// client 本包唯一的出站客户端，Init 时装配。
var client *Client

// Init 装配出站凭据（clientID={Name}，clientSecret=RemoteProxy.auth）。只在该服务装配依赖时调用一次。
//
// 空身份或空凭据直接崩掉启动：这类配置错误若留到运行期只会退化成 401，排查成本远高于启动失败。
func Init(clientID, clientSecret string) {
	if clientID == "" {
		panic("auth 出站身份为空：clientID 未配置")
	}
	if clientSecret == "" {
		panic("auth 出站凭据为空：RemoteProxy.auth.ClientSecret 未配置")
	}
	client = &Client{clientID: clientID, clientSecret: clientSecret}
}

// Client 持凭据与换来的票，换票缓存挂在它上面。
type Client struct {
	clientID     string
	clientSecret string

	mu        sync.Mutex
	bearer    string
	expiresAt time.Time
}
