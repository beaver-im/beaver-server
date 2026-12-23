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

package chat_models

import "beaver/common/models"

// ChatUserDelete 记录用户主动删除的消息（仅自己不可见）
// 对标大厂：不直接修改 ChatMessage 表，而是记录用户的删除行为。
// 多端同步按 created_at 时间戳游标增量拉取（GetSyncDeletedMessages，两端都是服务端时钟），
// 不需要 version 字段。
type ChatUserDelete struct {
	models.Model
	UserID    string `gorm:"size:64;index:idx_user_msg" json:"userId"`
	MessageID string `gorm:"size:64;index:idx_user_msg" json:"messageId"`
}
