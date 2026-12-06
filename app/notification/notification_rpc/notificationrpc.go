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
 */

package main

import (
	"beaver/common/zrpc_interceptor"
	"flag"
	"fmt"
	"os"

	"beaver/app/notification/notification_rpc/internal/config"
	eventserver "beaver/app/notification/notification_rpc/internal/server/event"
	inboxserver "beaver/app/notification/notification_rpc/internal/server/inbox"
	"beaver/app/notification/notification_rpc/internal/svc"
	"beaver/app/notification/notification_rpc/pb"
	"beaver/utils/beaverlog"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/notificationrpc.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	beaverlog.InitFromConf(c.RpcServerConf.ServiceConf)
	ctx := svc.NewServiceContext(c)

	// AdvertiseHost 显式指定时同步给 go-zero：它的注册地址只认 POD_IP。
	if c.AdvertiseHost != "" {
		_ = os.Setenv("POD_IP", c.AdvertiseHost)
	}
	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		pb.RegisterEventServer(grpcServer, eventserver.NewEventServer(ctx))
		pb.RegisterInboxServer(grpcServer, inboxserver.NewInboxServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	// 还原 HTTP 面验签后的身份结论，rpc logic 只从 context 取。
	s.AddUnaryInterceptors(zrpc_interceptor.IdentityServerInterceptor)

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
