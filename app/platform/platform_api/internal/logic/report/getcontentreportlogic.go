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
	"context"
	"errors"

	"beaver/app/platform/platform_models/report"
	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"gorm.io/gorm"
)

type GetContentReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewGetContentReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetContentReportLogic {
	return &GetContentReportLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("get_content_report", ctx)}
}

func (l *GetContentReportLogic) GetContentReport(req *types.GetContentReportReq) (*types.GetContentReportRes, error) {
	var report report_models.ContentReportModel
	if err := l.svcCtx.DB.Where("id = ?", req.ID).First(&report).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("举报不存在")
		}
		l.logger.Error(model.LogMsg{Text: "查询举报失败", Data: map[string]any{"id": req.ID, "err": err.Error()}})
		return nil, err
	}
	return &types.GetContentReportRes{Report: toContentReportItem(report)}, nil
}
