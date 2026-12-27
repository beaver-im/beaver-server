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
	pushcli "beaver/remote/push"

	"beaver/app/message/message_rpc/internal/config"

	agentcli "beaver/remote/agent"

	"beaver/app/relation/relation_rpc/client/friend"

	"beaver/app/relation/relation_rpc/client/group"

	"beaver/app/notification/notification_rpc/notification"
	opencli "beaver/remote/open"

	"beaver/app/account/account_rpc/client/user"

	"beaver/common/zrpc_interceptor"

	"beaver/commonconfig"
	"beaver/core/coregorm"

	"beaver/core/coreredis"

	"beaver/core/corerocketmq"

	"beaver/core/corewebhook"

	versionPkg "beaver/core/version"

	"github.com/go-redis/redis"

	"github.com/zeromicro/go-zero/zrpc"

	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config

	DB *gorm.DB

	Redis *redis.Client

	VersionGen *versionPkg.VersionGenerator

	UserRpc user.User

	FriendRpc friend.Friend

	GroupRpc group.Group

	NotificationRpc notification.Notification

	RocketMQ *corerocketmq.Client

	WebhookSender *corewebhook.WebhookSender
}

func NewServiceContext(c config.Config) *ServiceContext {

	mysqlDb := coregorm.InitGorm(c.Mysql.DataSource)

	client := coreredis.InitRedis(c.RedisConf.Addr, c.RedisConf.Password, c.RedisConf.Db)

	versionGen := versionPkg.NewVersionGenerator(client, mysqlDb)

	rpcOpt := zrpc.WithUnaryClientInterceptor(zrpc_interceptor.ClientInfoInterceptor)

	userRpc := user.NewUser(zrpc.MustNewClient(c.UserRpc, rpcOpt))

	friendRpc := friend.NewFriend(zrpc.MustNewClient(c.FriendRpc, rpcOpt))

	groupRpc := group.NewGroup(zrpc.MustNewClient(c.GroupRpc, rpcOpt))

	notificationRpc := notification.NewNotification(zrpc.MustNewClient(c.NotificationRpc, rpcOpt))

	// 装配各跨仓对端的 S2S 出站客户端（域名与凭据来自本服务 yaml）：
	// open=beaver-open；agent=beaver-ai（py）。
	commonconfig.Load(c.RemoteProxy)
	opencli.Init("message", c.RemoteProxy.Open.ClientSecret)
	agentcli.Init("message", c.RemoteProxy.Agent.ClientSecret)
	pushcli.Init("message", c.RemoteProxy.Push.ClientSecret)

	mqClient := corerocketmq.InitRocketMQ(corerocketmq.Options{
		Addr:      c.RocketMQ.Addr,
		AccessKey: c.RocketMQ.AccessKey,
		SecretKey: c.RocketMQ.SecretKey,
	})

	return &ServiceContext{
		Config: c,

		Redis: client,

		DB: mysqlDb,

		VersionGen: versionGen,

		UserRpc: userRpc,

		FriendRpc: friendRpc,

		GroupRpc: groupRpc,

		NotificationRpc: notificationRpc,

		RocketMQ: mqClient,

		WebhookSender: corewebhook.NewWebhookSender(

			corewebhook.Config{Timeout: 10, RetryCount: 3},

			newOpenWebhookLogWriter(),
		),
	}

}
