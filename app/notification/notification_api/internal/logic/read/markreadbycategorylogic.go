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
	pushcli "beaver/remote/push"
	"context"
	"errors"
	"time"

	"beaver/app/notification/notification_api/internal/svc"
	"beaver/app/notification/notification_api/internal/types"
	notification_models "beaver/app/notification/notification_models/notification"
	"beaver/common/wsEnum/wsCommandConst"
	"beaver/common/wsEnum/wsTypeConst"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"gorm.io/gorm"
)

type MarkReadByCategoryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 按分类标记所有通知为已读
func NewMarkReadByCategoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MarkReadByCategoryLogic {
	return &MarkReadByCategoryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("mark_read_by_category", ctx),
	}
}

// MarkReadByCategory 把分类已读水位推进到该用户该分类当前最大的收件箱版本。
// 未读数按 version > 水位 计算，无需逐行更新收件箱；多端通过游标版本同步。
func (l *MarkReadByCategoryLogic) MarkReadByCategory(req *types.MarkReadByCategoryReq) (resp *types.MarkReadByCategoryRes, err error) {
	userId := req.UserID
	category := req.Category
	if userId == "" || category == "" {
		return nil, errors.New("用户ID和分类不能为空")
	}

	now := time.Now()

	var maxVersion int64
	if err = l.svcCtx.DB.WithContext(l.ctx).
		Model(&notification_models.NotificationInbox{}).
		Where("user_id = ? AND category = ? AND is_deleted = ?", userId, category, false).
		Select("COALESCE(MAX(version), 0)").
		Scan(&maxVersion).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询分类最大版本失败",
			Data: map[string]any{"userId": userId, "category": category, "err": err.Error()},
		})
		return nil, err
	}

	var cursor notification_models.NotificationRead
	cursorErr := l.svcCtx.DB.WithContext(l.ctx).
		Where("user_id = ? AND category = ?", userId, category).
		Take(&cursor).Error
	if cursorErr != nil && !errors.Is(cursorErr, gorm.ErrRecordNotFound) {
		return nil, cursorErr
	}

	targetVersion := maxVersion
	if cursorErr == nil && cursor.Version > targetVersion {
		targetVersion = cursor.Version
	}

	versionChanged := cursorErr != nil || targetVersion != cursor.Version

	if cursorErr == nil {
		if err = l.svcCtx.DB.WithContext(l.ctx).Model(&notification_models.NotificationRead{}).
			Where("user_id = ? AND category = ?", userId, category).
			Updates(map[string]interface{}{
				"version":      targetVersion,
				"last_read_at": now,
				"updated_at":   now,
			}).Error; err != nil {
			return nil, err
		}
	} else {
		newCursor := &notification_models.NotificationRead{
			UserID:     userId,
			Category:   category,
			Version:    targetVersion,
			LastReadAt: &now,
		}
		if err = l.svcCtx.DB.WithContext(l.ctx).Create(newCursor).Error; err != nil {
			return nil, err
		}
	}

	if versionChanged && targetVersion > 0 {
		go func(userId string, category string, version int64) {
			payload := map[string]interface{}{
				"command":  wsCommandConst.NOTIFICATION,
				"type":     wsTypeConst.NotificationMarkReadReceive,
				"senderId": "",
				"targetId": userId,
				"body": map[string]interface{}{
					"tableUpdates": []map[string]interface{}{
						{
							"table":  "notification_read_cursor",
							"userId": userId,
							"data": []map[string]interface{}{
								{
									"version":  version,
									"category": category,
								},
							},
						},
					},
				},
				"conversationId": "",
			}
			pushcli.SendRealtimeApi(context.Background(), "sync", payload)
		}(userId, category, targetVersion)
	}

	l.logger.Info(model.LogMsg{
		Text: "按分类标记通知已读成功",
		Data: map[string]interface{}{
			"userId":      userId,
			"category":    category,
			"readVersion": targetVersion,
		},
	})

	resp = &types.MarkReadByCategoryRes{}
	return resp, nil
}
