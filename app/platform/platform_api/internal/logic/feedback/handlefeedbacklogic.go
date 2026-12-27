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

package feedback

import (
	"context"
	"errors"
	"strconv"
	"time"

	"beaver/app/platform/platform_models/feedback"
	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"gorm.io/gorm"
)

type HandleFeedbackLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewHandleFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandleFeedbackLogic {
	return &HandleFeedbackLogic{ctx: ctx, svcCtx: svcCtx, logger: beaverlog.New("handle_feedback", ctx)}
}

func (l *HandleFeedbackLogic) HandleFeedback(req *types.HandleFeedbackReq) (*types.HandleFeedbackRes, error) {
	if req.Status < 1 || req.Status > 4 {
		return nil, errors.New("无效的状态值")
	}

	var feedback feedback_models.FeedbackModel
	if err := l.svcCtx.DB.Where("id = ?", req.ID).First(&feedback).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("反馈记录不存在")
		}
		l.logger.Error(model.LogMsg{Text: "查询反馈失败", Data: map[string]any{"id": req.ID, "err": err.Error()}})
		return nil, err
	}

	handlerID, _ := strconv.ParseInt(req.HandlerID, 10, 64)
	now := time.Now()
	if err := l.svcCtx.DB.Model(&feedback).Updates(map[string]interface{}{
		"status":        feedback_models.FeedbackStatus(req.Status),
		"handle_result": req.HandleResult,
		"handler_id":    handlerID,
		"handle_time":   &now,
		"updated_at":    now,
	}).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "处理反馈失败", Data: map[string]any{"id": req.ID, "err": err.Error()}})
		return nil, errors.New("处理反馈失败")
	}

	l.logger.Info(model.LogMsg{Text: "处理反馈成功", Data: map[string]interface{}{"id": req.ID, "status": req.Status}})

	return &types.HandleFeedbackRes{}, nil
}
