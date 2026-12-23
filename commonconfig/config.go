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

// Package commonconfig 出站 S2S 端点注册表（仓级共享）。
//
// RemoteProxy 按「服务」扁平登记：每个子键是一个对端服务短名（account/open/push/…），
// 值是 BaseURL + ClientSecret。deploy/dist 下一目录一个服务；同服务内 api 与 rpc 共用
// 同一套机器身份（client_id = yaml Name 短名，不加 _api/_rpc）。
//
// 出站走对端标准 HTTP 契约 + 机器票 Bearer；本仓出站不使用 /internal/* 私有端点。
package commonconfig

const (
	// AuthClientCredentials OAuth2 客户端凭据换票，跨团队出站的标准方式。
	AuthClientCredentials = "client_credentials"
)

// JWTConf 外部票有效期参数（秒）。签发私钥只在 auth_api，本仓不持有密钥。
type JWTConf struct {
	AccessExpire int `json:",optional"`
}

// AuthConfigs 外部票有效期配置槽位；签发与验签密钥归 auth_api / 网关。
type AuthConfigs struct {
	User      JWTConf `json:",optional"`
	Developer JWTConf `json:",optional"`
	Admin     JWTConf `json:",optional"`
	Upload    JWTConf `json:",optional"`
}

// Endpoint 出站被调方 S2S 端点项：域名 + 鉴权方式 + 凭据。
//
// 没有 ClientID 字段：出站身份取本服务 Name 短名（与 S2S.Clients 键一致；同域 rpc 显式传同一短名）。
type Endpoint struct {
	BaseURL      string `json:",optional"`
	Auth         string `json:",optional"`
	ClientSecret string `json:",optional"`
}

// RemoteProxy 出站 S2S 端点注册表：yaml 键是对端服务短名。
type RemoteProxy struct {
	Gateway Endpoint `json:"gateway,optional"`
	Open    Endpoint `json:"open,optional"`
	Social  Endpoint `json:"social,optional"`
	Doc     Endpoint `json:"office,optional"`
	Agent   Endpoint `json:"agent,optional"`
	Push    Endpoint `json:"push,optional"`
	Asset   Endpoint `json:"asset,optional"`
	Auth    Endpoint `json:"auth,optional"`
}

// 各对端服务域名，由 Load 从服务自己的 yaml 灌入。
var (
	BeaverUrl string
	OpenUrl   string
	SocialUrl string
	DocUrl    string
	AgentUrl  string
	PushUrl   string
	AssetUrl  string
	AuthUrl   string
)

// Load 由各服务 NewServiceContext 在装配依赖前调一次。
func Load(p RemoteProxy) {
	BeaverUrl = p.Gateway.BaseURL
	OpenUrl = p.Open.BaseURL
	SocialUrl = p.Social.BaseURL
	DocUrl = p.Doc.BaseURL
	AgentUrl = p.Agent.BaseURL
	PushUrl = p.Push.BaseURL
	AssetUrl = p.Asset.BaseURL
	AuthUrl = p.Auth.BaseURL
}
