/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: Apache-2.0
 */

package commonconfig

import (
	"net"
	"os"
	"strings"

	"github.com/zeromicro/go-zero/core/netx"
)

// PodIP 返回环境变量 POD_IP（compose / K8s 注入的可达广播地址）。
func PodIP() string {
	return strings.TrimSpace(os.Getenv("POD_IP"))
}

// ResolveAdvertiseIP 决定注册到 etcd 的 IP。
// 有 POD_IP 则用 POD_IP；否则用非 0.0.0.0 的监听 host；再否则探测本机网卡（本地开发）。
func ResolveAdvertiseIP(listenHost string) string {
	if ip := PodIP(); ip != "" {
		return ip
	}
	if listenHost != "" && listenHost != "0.0.0.0" {
		return listenHost
	}
	return netx.InternalIp()
}

// EnsureRPCListenOn：go-zero zrpc 仅在 ListenOn host 为 0.0.0.0 时才会用 POD_IP 注册 etcd。
// 若已设置 POD_IP 而 yaml 里写死了其它 host，把 host 改为 0.0.0.0，监听仍覆盖所有网卡。
func EnsureRPCListenOn(listenOn string) string {
	if PodIP() == "" {
		return listenOn
	}
	host, port, err := net.SplitHostPort(listenOn)
	if err != nil {
		return listenOn
	}
	if host == "0.0.0.0" || host == "" {
		return listenOn
	}
	return net.JoinHostPort("0.0.0.0", port)
}