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

// Package agent 含 aiconfig 面出入参（与 chat 面同属 agent 服务），逐字段对齐对端 FastAPI handler 的 JSON。
//
// 放这里而非 remote/agent 内部，便于调用方只依赖类型、不依赖客户端实现。
package agent

import "encoding/json"

// GetAgentApi 取 Agent 编排配置：Req + Res + 本接口专属子类型。
type (
	// GetAgentReq 取 Agent 编排配置请求（agent_id 与 scene 二选一，agent_id 优先）。
	GetAgentReq struct {
		AgentID string `json:"agent_id"`
		Scene   string `json:"scene"`
	}

	// GetAgentRes 取 Agent 编排配置响应。
	GetAgentRes struct {
		Agent *GetAgentAgentItem `json:"agent"`
	}

	// GetAgentAgentItem Agent 编排配置项（agents 表一行，渠道无关）。
	// 人设/工作流只在 config_detail 里，内部键 snake_case，原样透传。
	GetAgentAgentItem struct {
		AgentID      string          `json:"agent_id"`
		Name         string          `json:"name"`
		Description  string          `json:"description"`
		Source       string          `json:"source"`
		Avatar       string          `json:"avatar"`
		Config       int             `json:"config"`
		ConfigDetail json.RawMessage `json:"config_detail,omitempty"`
		KnowledgeIDs string          `json:"knowledge_ids"`
		Status       int32           `json:"status"`
		Sort         int32           `json:"sort"`
	}
)
