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
	"beaver/app/account/account_rpc/client/user"
	accttypes "beaver/app/account/account_rpc/pb"
	"beaver/app/asset/asset_api/internal/config"
	"beaver/app/asset/asset_api/internal/middleware"
	"beaver/app/asset/asset_rpc/client/emoji"
	"beaver/app/asset/asset_rpc/client/file"
	assettypes "beaver/app/asset/asset_rpc/pb"
	"beaver/common/zrpc_interceptor"
	"beaver/commonconfig"
	"beaver/core/coregorm"
	"beaver/core/coreredis"
	versionPkg "beaver/core/version"
	authcli "beaver/remote/auth"
	pushcli "beaver/remote/push"
	"beaver/utils/jwts"

	"time"

	"github.com/go-redis/redis"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config      config.Config
	UserRpc     accttypes.UserClient
	FileRpc     assettypes.FileClient
	EmojiRpc    assettypes.EmojiClient
	DB          *gorm.DB
	Redis       *redis.Client
	VersionGen     *versionPkg.VersionGenerator
	TicketVerifier *jwts.Verifier
	MinioClient    *minio.Client // MinIO客户端，仅在配置了Endpoint时初始化，供上传与预览预签名使用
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

	commonconfig.Load(c.RemoteProxy)
	pushcli.Init(c.Name, c.RemoteProxy.Push.ClientSecret)
	authcli.Init(c.Name, c.RemoteProxy.Auth.ClientSecret)

	svc := &ServiceContext{
		Config:     c,
		DB:         mysqlDb,
		Redis:      client,
		VersionGen:     versionPkg.NewVersionGenerator(client, mysqlDb),
		TicketVerifier: verifier,
		UserRpc:    user.NewUser(zrpc.MustNewClient(c.UserRpc, zrpc.WithUnaryClientInterceptor(zrpc_interceptor.ClientInfoInterceptor))),
		FileRpc:    file.NewFile(zrpc.MustNewClient(c.AssetRpc, zrpc.WithUnaryClientInterceptor(zrpc_interceptor.ClientInfoInterceptor))),
		EmojiRpc:   emoji.NewEmoji(zrpc.MustNewClient(c.AssetRpc, zrpc.WithUnaryClientInterceptor(zrpc_interceptor.ClientInfoInterceptor))),
		JwtS2s:     middleware.NewJwtS2sMiddleware(c).Handle,
	}

	// 初始化MinIO客户端（仅在配置了Endpoint时）
	if c.Minio.Endpoint != "" {
		mClient, err := minio.New(c.Minio.Endpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(c.Minio.AccessKey, c.Minio.SecretKey, ""),
			Secure: c.Minio.UseSSL,
		})
		if err == nil {
			svc.MinioClient = mClient
		}
	}

	return svc
}
