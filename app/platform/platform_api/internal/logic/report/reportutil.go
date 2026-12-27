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

package report

import (
	"time"

	"beaver/app/platform/platform_models/report"
	"beaver/app/platform/platform_api/internal/types"
)

func toContentReportItem(r report_models.ContentReportModel) *types.ContentReportItem {
	return &types.ContentReportItem{
		ID:             uint64(r.ID),
		ReporterUserID: r.ReporterUserID,
		TargetType:     int32(r.TargetType),
		TargetID:       r.TargetID,
		ReasonType:     int32(r.ReasonType),
		Content:        r.Content,
		FileNames:      []string(r.FileNames),
		Status:         int32(r.Status),
		CaseID:         r.CaseID,
		HandlerID:      r.HandlerID,
		HandleRemark:   r.HandleRemark,
		CreatedAt:      time.Time(r.CreatedAt).Format(time.RFC3339),
	}
}
