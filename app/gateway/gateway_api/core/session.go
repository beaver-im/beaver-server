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

package core

import (
	"context"
	"errors"
	"sync"
	"time"

	authcli "beaver/remote/auth"
	remotetype "beaver/types/remote/auth"
	"beaver/utils/jwts"
)

// ticketAudience 把内部票平面映射到会话分区 audience。
// 与签票端 jwts.Audience* 一致；public 不验会话。
func ticketAudience(kind ticketKind) (string, bool) {
	switch kind {
	case ticketBeaver:
		return jwts.AudienceUser, true
	case ticketOpen:
		return jwts.AudienceDeveloper, true
	case ticketAdmin:
		return jwts.AudienceAdmin, true
	default:
		return "", false
	}
}

// 会话校验本地缓存参数：正/负结果都缓存 3s。
// 登出/踢设备后旧 token 最多还能用 3s（准实时作废），同时把鉴权中心的每请求压力降为缓存命中间隔级别；
// 鉴权中心网络错误不缓存，保持 fail-closed。
const (
	sessionCacheTTL   = 3 * time.Second
	sessionCacheLimit = 10000
)

type sessionCacheEntry struct {
	valid    bool
	slot     string
	expireAt time.Time
}

// sessionCache sid 级会话校验结果缓存，带过期淘汰与容量兜底。
type sessionCache struct {
	mu      sync.Mutex
	entries map[string]sessionCacheEntry
}

func newSessionCache() *sessionCache {
	return &sessionCache{entries: make(map[string]sessionCacheEntry)}
}

func (c *sessionCache) get(key string) (valid bool, slot string, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, hit := c.entries[key]
	if !hit {
		return false, "", false
	}
	if time.Now().After(e.expireAt) {
		delete(c.entries, key)
		return false, "", false
	}
	return e.valid, e.slot, true
}

func (c *sessionCache) put(key string, valid bool, slot string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// 容量兜底：超限先清一轮过期项，防止长期运行后死 sid 无限累积。
	if len(c.entries) >= sessionCacheLimit {
		now := time.Now()
		for k, e := range c.entries {
			if now.After(e.expireAt) {
				delete(c.entries, k)
			}
		}
	}
	c.entries[key] = sessionCacheEntry{valid: valid, slot: slot, expireAt: time.Now().Add(sessionCacheTTL)}
}

// verifySession 强制会话校验：验签通过后再查鉴权中心，sid 不在即拒绝。
// 这是"token 过期/重新登录/登出/踢设备后旧 token 仍能访问"的根治点——
// 每请求先查本地 3s 缓存，未命中再查鉴权中心，作废准实时生效（≤3s）。
// 回传会话槽位（C 端为设备槽位），供转发头 Beaver-Slot 使用；无槽位返回空串。
//
// 无 sid 的票一律拒绝，不留兜底；临时票 beaver:upload 不走网关验票（asset 自验），不在此路径。
func (p Proxy) verifySession(ctx context.Context, kind ticketKind, claims *jwts.CustomClaims, deviceID string) (string, error) {
	aud, ok := ticketAudience(kind)
	if !ok {
		return "", nil // public 路由不验会话
	}
	if claims == nil || claims.SID == "" {
		return "", errors.New("票据缺少会话标识")
	}
	cacheKey := aud + ":" + claims.SID + ":" + deviceID
	if valid, slot, ok := p.sessions.get(cacheKey); ok {
		if !valid {
			return "", errors.New("登录状态已失效，请重新登录")
		}
		return slot, nil
	}
	res, err := authcli.VerifySessionApi(ctx, remotetype.VerifySessionReq{
		SID:      claims.SID,
		Audience: aud,
		UserID:   claims.UserID,
	})
	if err != nil {
		return "", errors.New("会话校验失败")
	}
	slot := ""
	if res != nil {
		slot = res.Slot
	}
	p.sessions.put(cacheKey, res != nil && res.Valid, slot)
	if res == nil || !res.Valid {
		return "", errors.New("登录状态已失效，请重新登录")
	}
	return slot, nil
}
