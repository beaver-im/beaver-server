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

	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	feedback_models "beaver/app/platform/platform_models/feedback"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type SubmitFeedbackLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewSubmitFeedbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubmitFeedbackLogic {
	return &SubmitFeedbackLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("submit_feedback", ctx),
	}
}

func (l *SubmitFeedbackLogic) SubmitFeedback(req *types.SubmitFeedbackReq) (*types.SubmitFeedbackRes, error) {
	if req.UserID == "" {
		return nil, errors.New("用户ID不能为空")
	}
	if req.Content == "" {
		return nil, errors.New("反馈内容不能为空")
	}
	if req.Type < 1 || req.Type > 4 {
		return nil, errors.New("反馈类型不合法")
	}

	feedback := feedback_models.FeedbackModel{
		UserID:    req.UserID,
		Content:   req.Content,
		Type:      feedback_models.FeedbackType(req.Type),
		Status:    feedback_models.FeedbackStatusPending,
		FileNames: feedback_models.FileNames(req.FileNames),
	}
	if err := l.svcCtx.DB.Create(&feedback).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "提交反馈失败", Data: map[string]any{"userId": req.UserID, "err": err.Error()}})
		return nil, errors.New("提交反馈失败")
	}

	l.logger.Info(model.LogMsg{Text: "提交反馈成功", Data: map[string]interface{}{"userId": req.UserID, "type": req.Type}})

	return &types.SubmitFeedbackRes{}, nil
}
