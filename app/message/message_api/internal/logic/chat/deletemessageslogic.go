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

package logic

import (
	"context"

	"beaver/app/message/message_api/internal/svc"
	"beaver/app/message/message_api/internal/types"
	message_models "beaver/app/message/message_models/chat"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type DeleteMessagesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 批量删除消息(仅自己不可见)
func NewDeleteMessagesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteMessagesLogic {
	return &DeleteMessagesLogic{
		ctx:    ctx,
		logger: beaverlog.New("delete_messages", ctx),
		svcCtx: svcCtx,
	}
}

func (l *DeleteMessagesLogic) DeleteMessages(req *types.DeleteMessagesReq) (resp *types.DeleteMessagesRes, err error) {
	// 1. 批量记录删除记录
	// 对标大厂：这里不改主表状态，而是插入标记表，让同步和历史记录接口过滤
	deleteRecords := make([]message_models.ChatUserDelete, 0)
	for _, msgID := range req.MessageIDs {
		deleteRecords = append(deleteRecords, message_models.ChatUserDelete{
			UserID:    req.UserID,
			MessageID: msgID,
		})
	}

	if len(deleteRecords) == 0 {
		l.logger.Warn(model.LogMsg{
			Text: "删除消息列表为空",
			Data: map[string]any{"userId": req.UserID},
		})
		return &types.DeleteMessagesRes{}, nil
	}

	// 3. 执行入库 (使用 Create 批量插入)
	err = l.svcCtx.DB.Create(&deleteRecords).Error
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "批量删除消息失败",
			Data: map[string]any{
				"userId": req.UserID,
				"count":  len(req.MessageIDs),
				"err":    err.Error(),
			},
		})
		return nil, err
	}

	l.logger.Info(model.LogMsg{
		Text: "批量删除消息成功",
		Data: map[string]any{
			"userId": req.UserID,
			"count":  len(req.MessageIDs),
		},
	})

	return &types.DeleteMessagesRes{}, nil
}
