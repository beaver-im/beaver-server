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

// ChatMessageReaction 消息表情回应（对标大厂：独立附属资源，不是消息类型，不占 seq、不产生未读）
// 一人一表情只有一条（唯一索引），重复 add 幂等、remove 幂等；
// 变更通过 WS 增量事件（ChatMessageReactionReceive）广播，对标 Telegram MessageReactionUpdated。
type ChatMessageReaction struct {
	models.Model
	MessageID      string `gorm:"size:64;uniqueIndex:uniq_msg_user_emoji;index:idx_msg_emoji" json:"messageId"`
	ConversationID string `gorm:"size:128;index" json:"conversationId"`
	UserID         string `gorm:"size:64;uniqueIndex:uniq_msg_user_emoji" json:"userId"`
	EmojiID        string `gorm:"size:64;uniqueIndex:uniq_msg_user_emoji" json:"emojiId"` // 表情ID（asset 域 Emoji.EmojiID，全局唯一）
}
