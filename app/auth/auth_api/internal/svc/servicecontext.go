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

package svc

import (
	"beaver/app/auth/auth_api/internal/config"
	"beaver/app/auth/auth_api/internal/middleware"
	"beaver/core/coreredis"
	"beaver/utils/jwts"

	"github.com/go-redis/redis"
	"github.com/zeromicro/go-zero/rest"
)

type ServiceContext struct {
	Config       config.Config
	Redis        *redis.Client
	S2s          rest.Middleware
	TicketSigner *jwts.Signer
}

func NewServiceContext(c config.Config) *ServiceContext {
	if len(c.Ticket.Issuers) == 0 {
		panic("外部票签发授权表 Ticket.Issuers 未配置")
	}
	for _, aud := range []string{jwts.AudienceUser, jwts.AudienceDeveloper, jwts.AudienceAdmin, jwts.AudienceUpload} {
		if c.Ticket.MaxTTL[aud] <= 0 {
			panic("外部票有效期上限 Ticket.MaxTTL 未配置: " + aud)
		}
	}
	rotating := make([]jwts.RotatingKey, 0, len(c.Ticket.RotatingKeys))
	for _, rk := range c.Ticket.RotatingKeys {
		rotating = append(rotating, jwts.RotatingKey{
			KeyID: rk.KeyID, PrivateKeyPEM: rk.PrivateKeyPEM, PrivateKeyFile: rk.PrivateKeyFile,
		})
	}
	signer, err := jwts.NewSigner(c.Ticket.KeyID, c.Ticket.Issuer, c.Ticket.PrivateKeyPEM, c.Ticket.PrivateKeyFile, rotating)
	if err != nil {
		panic("外部票签发器装配失败: " + err.Error())
	}
	rdb := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.Db)
	return &ServiceContext{
		Config:       c,
		Redis:        rdb,
		S2s:          middleware.NewS2sMiddleware(c).Handle,
		TicketSigner: signer,
	}
}
