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

package asset

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"beaver/commonconfig"
	"beaver/utils/ajax"
)

const (
	tokenTTL  = 30 * time.Minute
	tokenSkew = 30 * time.Second
)

func Post[Res, Req any](ctx context.Context, path string, header http.Header, body Req) (*Res, error) {
	if client == nil {
		return nil, fmt.Errorf("asset：出站未初始化（remote/asset.Init 未调用）")
	}
	h, err := client.authHeader(ctx, header)
	if err != nil {
		return nil, fmt.Errorf("asset：换取出站令牌失败: %w", err)
	}
	return ajax.Post[Res](ctx, commonconfig.AssetUrl+path, "", h, body)
}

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

func (c *Client) bearerToken(ctx context.Context) (string, error) {
	if c == nil || c.clientID == "" || c.clientSecret == "" {
		return "", fmt.Errorf("asset 出站身份或凭据未配置")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.bearer != "" && time.Now().Before(c.expiresAt.Add(-tokenSkew)) {
		return c.bearer, nil
	}
	tok, exp, err := c.exchange(ctx)
	if err != nil {
		return "", err
	}
	c.bearer, c.expiresAt = tok, exp
	return c.bearer, nil
}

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