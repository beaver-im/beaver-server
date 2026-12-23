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

package auth

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"beaver/commonconfig"
	remotetype "beaver/types/remote/auth"
	"beaver/utils/ajax"
)

const (
	tokenTTL  = 30 * time.Minute
	tokenSkew = 30 * time.Second
)

// Post 发一次 POST 的 JSON 请求，返回值是信封 result 解成的 Res。
func Post[Res, Req any](ctx context.Context, path string, header http.Header, body Req) (*Res, error) {
	if client == nil {
		return nil, fmt.Errorf("auth：出站未初始化（remote/auth.Init 未调用）")
	}
	h, err := client.authHeader(ctx, header)
	if err != nil {
		return nil, fmt.Errorf("auth：换取出站令牌失败: %w", err)
	}
	return ajax.Post[Res](ctx, commonconfig.AuthUrl+path, "", h, body)
}

// authHeader 把调用方给的头复制一份，再补上 Authorization。
func (c *Client) authHeader(ctx context.Context, header http.Header) (http.Header, error) {
	bearer, err := c.bearerToken(ctx)
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	for k, vs := range header {
		for _, v := range vs {
			h.Set(k, v)
		}
	}
	h.Set("Authorization", bearer)
	return h, nil
}

// bearerToken 取本次请求要带的 Authorization 值，必要时先去换票。
// 缓存到过期前 30 秒；锁住整个换票过程，让同时到达的一批请求只打一次 /issue。
func (c *Client) bearerToken(ctx context.Context) (string, error) {
	if c == nil || c.clientID == "" || c.clientSecret == "" {
		return "", fmt.Errorf("auth 出站身份或凭据未配置")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.bearer != "" && time.Now().Before(c.expiresAt.Add(-tokenSkew)) {
		return c.bearer, nil
	}
	bearer, exp, err := c.exchange(ctx)
	if err != nil {
		return "", err
	}
	c.bearer, c.expiresAt = bearer, exp
	return bearer, nil
}

// exchange 换密钥：凭据交给 token.go 的 GetTokenApi 换一次票，这里只算过期时间。
func (c *Client) exchange(ctx context.Context) (string, time.Time, error) {
	token, expiresIn, err := GetTokenApi(ctx, c.clientID, c.clientSecret)
	if err != nil {
		return "", time.Time{}, err
	}

	ttl := tokenTTL
	if expiresIn > 0 {
		ttl = time.Duration(expiresIn) * time.Second
	}
	return "Bearer " + token, time.Now().Add(ttl), nil
}

// IssueTicketApi 签发外部票并注册会话（全系统唯一签发口，登录/上传服务调用）。
func IssueTicketApi(ctx context.Context, req remotetype.IssueTicketReq) (*remotetype.IssueTicketRes, error) {
	return Post[remotetype.IssueTicketRes](ctx,
		"/beaver/api/auth/session/v1/issue_ticket", nil, req)
}

// VerifySessionApi 校验会话（网关验签后每请求调用）。
// 会话不存在返回 valid=false（不视为调用错误，由调用方决定 401）。
// Slot 随回包带出（会话槽位），网关写 Beaver-Slot 转发头用。
func VerifySessionApi(ctx context.Context, req remotetype.VerifySessionReq) (*remotetype.VerifySessionRes, error) {
	return Post[remotetype.VerifySessionRes](ctx,
		"/beaver/api/auth/session/v1/verify", nil, req)
}

// ListSessionsApi 列出用户当前全部活跃会话（设备列表等场景）。
func ListSessionsApi(ctx context.Context, req remotetype.ListSessionsReq) (*remotetype.ListSessionsRes, error) {
	return Post[remotetype.ListSessionsRes](ctx,
		"/beaver/api/auth/session/v1/list", nil, req)
}

// RevokeSessionApi 作废会话（登出/踢设备/改密时调用）。
func RevokeSessionApi(ctx context.Context, req remotetype.RevokeSessionReq) error {
	_, err := Post[remotetype.RevokeSessionRes](ctx,
		"/beaver/api/auth/session/v1/revoke", nil, req)
	return err
}
