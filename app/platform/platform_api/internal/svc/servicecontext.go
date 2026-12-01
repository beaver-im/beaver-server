/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package svc

import (
	"errors"

	"beaver/app/asset/asset_rpc/client/file"
	assettypes "beaver/app/asset/asset_rpc/pb"
	"beaver/app/platform/platform_api/internal/config"
	"beaver/app/platform/platform_api/internal/middleware"
	platformcli "beaver/app/platform/platform_rpc/platform"
	"beaver/common/zrpc_interceptor"
	"beaver/core/coregorm"
	"beaver/core/coreredis"
	"beaver/core/corerocketmq"
	orgseed "beaver/database/org"
	"beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"github.com/go-redis/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/gorm"
)

type InstanceView struct {
	OrgID   string
	OrgName string
	ErrMsg  string
}

type ServiceContext struct {
	Config      config.Config
	DB          *gorm.DB
	Redis       *redis.Client
	FileRpc     assettypes.FileClient
	PlatformRpc platformcli.Platform
	RocketMQ    *corerocketmq.Client
	Instance    InstanceView
	// JwtS2s 由 .api 的 @server 声明接线（用户票 / 机器票分开挂）。
	JwtS2s rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)
	client := coreredis.InitRedis(c.Redis.Addr, c.Redis.Password, c.Redis.Db)
	rpcOpt := zrpc.WithUnaryClientInterceptor(zrpc_interceptor.ClientInfoInterceptor)
	mqClient := corerocketmq.InitRocketMQ(corerocketmq.Options{
		Addr:      c.RocketMQ.Addr,
		AccessKey: c.RocketMQ.AccessKey,
		SecretKey: c.RocketMQ.SecretKey,
	})

	return &ServiceContext{
		Config:      c,
		DB:          mysqlDb,
		Redis:       client,
		FileRpc:     file.NewFile(zrpc.MustNewClient(c.FileRpc, rpcOpt)),
		PlatformRpc: platformcli.NewPlatform(zrpc.MustNewClient(c.PlatformRpc, rpcOpt)),
		RocketMQ:    mqClient,
		Instance:    loadInstance(mysqlDb),
		JwtS2s:      middleware.NewJwtS2sMiddleware(c).Handle,
	}
}

func loadInstance(orgDB *gorm.DB) InstanceView {
	orgInfo, err := orgseed.Load(orgDB)
	if err != nil {
		beaverlog.New("service-context").Error(model.LogMsg{
			Text: "加载组织失败",
			Data: map[string]any{"err": err.Error()},
		})
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return InstanceView{ErrMsg: "组织尚未初始化"}
		}
		return InstanceView{ErrMsg: "查询组织失败"}
	}
	return InstanceView{
		OrgID:   orgInfo.OrgID,
		OrgName: orgInfo.OrgName,
	}
}
