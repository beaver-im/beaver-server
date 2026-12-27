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

package coreetcd

import (
	"time"

	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	clientv3 "go.etcd.io/etcd/client/v3"
)

/**
 * @description: 初始化etcd
 */
func InitEtcd(add, user, pass string) *clientv3.Client {
	cfg := clientv3.Config{
		Endpoints:   []string{add},
		DialTimeout: 5 * time.Second,
	}
	if user != "" {
		cfg.Username = user
		cfg.Password = pass
	}
	cli, err := clientv3.New(cfg)

	if err != nil {
		beaverlog.New("etcd").Error(model.LogMsg{
			Text: "连接etcd失败",
			Data: map[string]any{"addr": add, "err": err.Error()},
		})
		panic(err)
	}
	return cli
}
