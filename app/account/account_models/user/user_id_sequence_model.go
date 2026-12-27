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

package user_models

import (
	"beaver/common/models"
)

// 工号数字段起始序号（含）；发号器表中 last_seq 表示已分配的最大数字段。
const UserIDSeqFloor int64 = 100000

// UserIDSequenceModel 用户工号发号状态，一行对应一种 UserType。
type UserIDSequenceModel struct {
	models.Model
	UserType int8  `gorm:"uniqueIndex;not null"`
	LastSeq  int64 `gorm:"not null"`
}

func (UserIDSequenceModel) TableName() string {
	return "user_id_sequences"
}
