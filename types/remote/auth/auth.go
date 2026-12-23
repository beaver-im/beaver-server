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

// Package auth 鉴权中心（auth_api）对端契约类型。remote/auth 不依赖 auth_api 模块。
package auth

// 会话注册/校验/作废共用 audience 分区：
// 取值与签票端 jwts.Audience* 一致（beaver:user / beaver:admin / beaver:developer）；
// 临时票 beaver:upload 不是登录态，不进会话，不在本契约内。
type (
	// IssueTicketReq 唯一外部票签发口：auth 在同一次 Pipeline 内签票并注册会话。
	IssueTicketReq struct {
		Audience string `json:"audience"`
		UserID   string `json:"userId"`
		NickName string `json:"nickName,omitempty"`
		DeviceID string `json:"deviceId,omitempty"`
		Group    string `json:"group"` // 互踢槽位：登录票必填（C 端传 app/desktop/web/miniapp，后台传 backend，门户传 portal）；上传票不传
		TTL      int64  `json:"ttl"`   // 秒
	}

	// IssueTicketRes 签票结果；上传能力票不建会话，SID 为空。
	IssueTicketRes struct {
		Token    string `json:"token"`
		SID      string `json:"sid"`
		ExpireAt int64  `json:"expireAt"`
	}

	// VerifySessionReq 网关验签后校验会话。
	VerifySessionReq struct {
		SID      string `json:"sid"`
		Audience string `json:"audience"`
		UserID   string `json:"userId"`
	}

	// VerifySessionRes 校验结果：valid=false 即会话已失效（登出/被踢/重登覆盖），网关应回 401。
	// Slot 为会话槽位（C 端为设备槽位），网关凭它写 Beaver-Slot 转发头。
	VerifySessionRes struct {
		Valid bool   `json:"valid"`
		Slot  string `json:"slot,omitempty"`
	}

	// ListSessionsReq 列出用户当前全部会话（设备列表等场景）。
	ListSessionsReq struct {
		Audience string `json:"audience"`
		UserID   string `json:"userId"`
	}

	// SessionInfo 单条活跃会话。
	SessionInfo struct {
		Slot     string `json:"slot"`
		DeviceID string `json:"deviceId"`
	}

	// ListSessionsRes 该用户当前全部活跃会话。
	ListSessionsRes struct {
		Sessions []SessionInfo `json:"sessions"`
	}

	// RevokeSessionReq 作废会话：deviceId 非空=只踢该设备；空=该用户全端下线。
	RevokeSessionReq struct {
		Audience string `json:"audience"`
		UserID   string `json:"userId"`
		DeviceID string `json:"deviceId,omitempty"`
	}

	// RevokeSessionRes 作废回包（无业务字段）。
	RevokeSessionRes struct{}
)
