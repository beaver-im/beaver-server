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
	"errors"
	"context"
	"time"

	"beaver/app/platform/platform_models/report"
	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

)

type UpdateContentReportsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewUpdateContentReportsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateContentReportsLogic {
	return &UpdateContentReportsLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("update_content_reports", ctx)}
}

func (l *UpdateContentReportsLogic) UpdateContentReports(req *types.UpdateContentReportsReq) (*types.UpdateContentReportsRes, error) {
	if len(req.IDs) == 0 {
		return &types.UpdateContentReportsRes{}, nil
	}

	updates := map[string]interface{}{"handler_id": req.HandlerID, "handle_remark": req.HandleRemark}
	switch req.Action {
	case 1:
		updates["status"] = report_models.ReportStatusAccepted
		if req.CaseID > 0 {
			updates["case_id"] = req.CaseID
		}
	case 2:
		updates["status"] = report_models.ReportStatusRejected
	case 3:
		updates["status"] = report_models.ReportStatusResolved
	default:
		return nil, errors.New("无效的操作类型")
	}

	result := l.svcCtx.DB.Model(&report_models.ContentReportModel{}).Where("id IN ?", req.IDs).Updates(updates)
	if result.Error != nil {
		l.logger.Error(model.LogMsg{Text: "更新举报失败", Data: map[string]any{"ids": req.IDs, "action": req.Action, "err": result.Error.Error()}})
		return nil, errors.New("更新失败")
	}
	_ = time.Now()
	l.logger.Info(model.LogMsg{Text: "更新举报成功", Data: map[string]interface{}{"ids": req.IDs, "action": req.Action, "affected": result.RowsAffected}})
	return &types.UpdateContentReportsRes{AffectedCount: result.RowsAffected}, nil
}
