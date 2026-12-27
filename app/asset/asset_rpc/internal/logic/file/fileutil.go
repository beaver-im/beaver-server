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

package filelogic

import (
	"time"

	file_models "beaver/app/asset/asset_models/file"
	"beaver/app/asset/asset_rpc/pb"
)

func toFileItem(f file_models.FileModel) *pb.FileItem {
	return &pb.FileItem{
		Id:           uint64(f.ID),
		FileKey:      f.FileKey,
		OriginalName: f.OriginalName,
		Size:         f.Size,
		Path:         f.Path,
		Md5:          f.Md5,
		Type:         f.Type,
		Source:       string(f.Source),
		CreatedAt:    time.Time(f.CreatedAt).Format(time.RFC3339),
		UpdatedAt:    time.Time(f.UpdatedAt).Format(time.RFC3339),
	}
}
