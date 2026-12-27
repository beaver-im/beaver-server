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

package workbench

import (
	"errors"
	"context"
	"strings"

	"beaver/app/platform/platform_models/workbench"
	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

)

type DeleteWorkbenchAppLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewDeleteWorkbenchAppLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteWorkbenchAppLogic {
	return &DeleteWorkbenchAppLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("delete_workbench_app", ctx)}
}

func (l *DeleteWorkbenchAppLogic) DeleteWorkbenchApp(req *types.DeleteWorkbenchAppReq) (*types.DeleteWorkbenchAppRes, error) {
	if strings.TrimSpace(req.WorkbenchAppID) == "" {
		return nil, errors.New("应用 ID 不能为空")
	}

	result := l.svcCtx.DB.Where("workbench_app_id = ?", req.WorkbenchAppID).Delete(&workbench_models.WorkbenchApp{})
	if result.Error != nil {
		l.logger.Error(model.LogMsg{Text: "删除工作台应用失败", Data: map[string]any{"workbenchAppId": req.WorkbenchAppID, "err": result.Error.Error()}})
		return nil, errors.New("删除工作台应用失败")
	}
	if result.RowsAffected == 0 {
		return nil, errors.New("工作台应用不存在")
	}

	l.logger.Info(model.LogMsg{Text: "删除工作台应用成功", Data: map[string]interface{}{"workbenchAppId": req.WorkbenchAppID}})

	return &types.DeleteWorkbenchAppRes{}, nil
}
