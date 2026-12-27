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

// Package asset 本仓 → asset_api 的 S2S 出站客户端。
package asset

import (
	"sync"
	"time"
)

var client *Client

// Init 装配出站凭据（clientID={Name}，clientSecret=RemoteProxy.asset）。
func Init(clientID, clientSecret string) {
	if clientID == "" {
		panic("asset 出站身份为空：clientID 未配置")
	}
	if clientSecret == "" {
		panic("asset 出站凭据为空：RemoteProxy.asset.ClientSecret 未配置")
	}
	client = &Client{clientID: clientID, clientSecret: clientSecret}
}

type Client struct {
	clientID     string
	clientSecret string

	mu        sync.Mutex
	bearer    string
	expiresAt time.Time
}