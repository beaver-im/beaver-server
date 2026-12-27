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
 */

package svc

import (
	"beaver/app/account/account_api/internal/config"
	"beaver/app/account/account_api/internal/middleware"
	"beaver/app/account/account_rpc/client/auth"
	"beaver/app/account/account_rpc/client/user"
	accttypes "beaver/app/account/account_rpc/pb"
	"beaver/app/notification/notification_rpc/notification"
	"beaver/app/relation/relation_rpc/client/friend"
	"beaver/app/relation/relation_rpc/client/group"
	"beaver/app/relation/relation_rpc/pb"
	"beaver/common/zrpc_interceptor"
	"beaver/commonconfig"
	"beaver/core/coregorm"
	"beaver/core/coreredis"
	versionPkg "beaver/core/version"
	assetcli "beaver/remote/asset"
	authcli "beaver/remote/auth"
	opencli "beaver/remote/open"
	pushcli "beaver/remote/push"
	"beaver/utils/jwts"

	"time"

	"github.com/go-redis/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config          config.Config
	DB              *gorm.DB
	Redis           *redis.Client
	UserRpc         accttypes.UserClient
	AuthRpc         auth.Auth
	FriendRpc       pb.FriendClient
	GroupRpc        pb.GroupClient
	NotificationRpc notification.Notification
	VersionGen      *versionPkg.VersionGenerator
	TicketVerifier  *jwts.Verifier
	// JwtS2s 由 .api 的 @server 声明接线，goctl 生成 WithMiddlewares 注入。
	JwtS2s rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	verifier, err := jwts.NewVerifier(c.TicketVerify.Issuer, c.TicketVerify.JWKS, c.TicketVerify.JWKSFile, c.TicketVerify.JWKSURL, time.Duration(c.TicketVerify.RefreshSec)*time.Second)
	if err != nil {
		panic("外部票公钥装配失败: " + err.Error())
	}
	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)
	client := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.Db)
	versionGen := versionPkg.NewVersionGenerator(client, mysqlDb)
	rpcOpt := zrpc.WithUnaryClientInterceptor(zrpc_interceptor.ClientInfoInterceptor)

	// 装配开放接口服务（beaver-open 独立仓）S2S 出站客户端：域名与凭据来自本服务 yaml。
	commonconfig.Load(c.RemoteProxy)
	opencli.Init(c.Name, c.RemoteProxy.Open.ClientSecret)
	pushcli.Init(c.Name, c.RemoteProxy.Push.ClientSecret)
	if c.RemoteProxy.Asset.BaseURL != "" && c.RemoteProxy.Asset.ClientSecret != "" {
		assetcli.Init(c.Name, c.RemoteProxy.Asset.ClientSecret)
	}
	// 装配鉴权中心出站客户端：登录注册会话、登出/踢设备/改密作废会话。
	authcli.Init(c.Name, c.RemoteProxy.Auth.ClientSecret)

	return &ServiceContext{
		Config:          c,
		Redis:           client,
		DB:              mysqlDb,
		UserRpc:         user.NewUser(zrpc.MustNewClient(c.AccountRpc, rpcOpt)),
		AuthRpc:         auth.NewAuth(zrpc.MustNewClient(c.AccountRpc, rpcOpt)),
		FriendRpc:       friend.NewFriend(zrpc.MustNewClient(c.RelationRpc, rpcOpt)),
		GroupRpc:        group.NewGroup(zrpc.MustNewClient(c.RelationRpc, rpcOpt)),
		NotificationRpc: notification.NewNotification(zrpc.MustNewClient(c.NotificationRpc, rpcOpt)),
		VersionGen:      versionGen,
		TicketVerifier:  verifier,
		JwtS2s:          middleware.NewJwtS2sMiddleware(c).Handle,
	}
}
