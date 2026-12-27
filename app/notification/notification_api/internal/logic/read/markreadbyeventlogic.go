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

type MarkReadByEventLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 按事件ID标记单个通知已读
func NewMarkReadByEventLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MarkReadByEventLogic {
	return &MarkReadByEventLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("mark_read_by_event", ctx),
	}
}

// MarkReadByEvent 单条已读：写 is_read 并推进该行版本，同时推给其他端同步。
func (l *MarkReadByEventLogic) MarkReadByEvent(req *types.MarkReadByEventReq) (resp *types.MarkReadByEventRes, err error) {
	userId := req.UserID
	eventId := req.EventID
	if userId == "" || eventId == "" {
		return &types.MarkReadByEventRes{}, errors.New("用户ID和事件ID不能为空")
	}

	var row notification_models.NotificationInbox
	if err = l.svcCtx.DB.WithContext(l.ctx).
		Where("user_id = ? AND event_id = ? AND is_deleted = ?", userId, eventId, false).
		Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &types.MarkReadByEventRes{}, nil
		}
		return nil, err
	}
	if row.IsRead {
		return &types.MarkReadByEventRes{}, nil
	}

	nextVersion := l.svcCtx.VersionGen.GetNextVersion(notification_models.VersionScopeInboxPerUser, "user_id", userId)
	if nextVersion == -1 {
		return nil, errors.New("生成收件箱版本失败")
	}

	now := time.Now()
	if err = l.svcCtx.DB.WithContext(l.ctx).Model(&notification_models.NotificationInbox{}).
		Where("id = ?", row.ID).
		Updates(map[string]interface{}{
			"is_read": true,
			"read_at": now,
			"version": nextVersion,
		}).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "按事件标记通知已读失败",
			Data: map[string]any{"userId": userId, "eventId": eventId, "err": err.Error()},
		})
		return nil, err
	}

	go func() {
		payload := map[string]interface{}{
			"command":  wsCommandConst.NOTIFICATION,
			"type":     wsTypeConst.NotificationReceive,
			"senderId": "",
			"targetId": userId,
			"body": map[string]interface{}{
				"tableUpdates": []map[string]interface{}{
					{
						"table":  "notification_inbox",
						"userId": userId,
						"data": []map[string]interface{}{
							{
								"version": nextVersion,
								"eventId": eventId,
							},
						},
					},
				},
			},
			"conversationId": "",
		}
		pushcli.SendRealtimeApi(context.Background(), "sync", payload)
	}()

	l.logger.Info(model.LogMsg{
		Text: "按事件标记通知已读成功",
		Data: map[string]interface{}{
			"userId":  userId,
			"eventId": eventId,
			"version": nextVersion,
		},
	})

	return &types.MarkReadByEventRes{}, nil
}
