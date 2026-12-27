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

package logic

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"github.com/go-redis/redis"
)

// registerSessionScript 原子完成「互踢同槽位旧会话 → 写新会话体 → 挂到用户索引」。
// 遍历该用户 SET 里的 sid，slot 相同的一律删除（含自身重新登录）；
// SET 中已失效的悬空 sid（主记录 TTL 先到期被逐出）顺手清理，保证索引与主记录一致。
var registerSessionScript = redis.NewScript(`
local sids = redis.call('SMEMBERS', KEYS[1])
for _, s in ipairs(sids) do
  if s ~= ARGV[1] then
    local raw = redis.call('GET', 'authz:sid:' .. ARGV[4] .. ':' .. s)
    local kick = false
    if raw then
      local ok, body = pcall(cjson.decode, raw)
      kick = ok and body.slot == ARGV[5]
    else
      kick = true
    end
    if kick then
      redis.call('DEL', 'authz:sid:' .. ARGV[4] .. ':' .. s)
      redis.call('SREM', KEYS[1], s)
    end
  end
end
redis.call('SET', KEYS[2], ARGV[2], 'EX', ARGV[3])
redis.call('SADD', KEYS[1], ARGV[1])
redis.call('EXPIRE', KEYS[1], ARGV[3])
return 1
`)

// registerSession 写 sid 主记录 + 挂用户索引；同一 (aud, user, slot) 的旧会话当场删除，
// 保证重新登录让旧票据立即失效。slot 必填，只由 auth 的签发口调用。
func registerSession(ctx context.Context, rdb *redis.Client, aud, sid, userID, deviceID, slot string, ttl time.Duration) error {
	if slot == "" {
		return errors.New("会话槽位不能为空")
	}
	body, err := json.Marshal(sessionBody{UserID: userID, DeviceID: deviceID, Slot: slot})
	if err != nil {
		return errors.New("会话体序列化失败")
	}
	secs := int64(ttl.Seconds())
	if secs < 1 {
		return errors.New("会话有效期无效")
	}
	if err = registerSessionScript.Run(rdb, []string{uidKey(aud, userID), sidKey(aud, sid)},
		sid, string(body), secs, aud, slot).Err(); err != nil {
		beaverlog.New("RegisterSession", ctx).Error(model.LogMsg{Text: "注册会话失败", Data: map[string]any{
			"audience": aud, "userId": userID, "err": err.Error(),
		}})
		return errors.New("注册会话失败")
	}
	return nil
}
