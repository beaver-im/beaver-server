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

	"beaver/app/notification/notification_api/internal/svc"
	"beaver/app/notification/notification_api/internal/types"
	notification_models "beaver/app/notification/notification_models/notification"
	"beaver/common/wsEnum/wsCommandConst"
	"beaver/common/wsEnum/wsTypeConst"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"gorm.io/gorm"
)

type DeleteNotificationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 按事件ID删除单个通知
func NewDeleteNotificationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteNotificationLogic {
	return &DeleteNotificationLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("delete_notification", ctx),
	}
}

func (l *DeleteNotificationLogic) DeleteNotification(req *types.DeleteNotificationReq) (resp *types.DeleteNotificationRes, err error) {
	userId := req.UserID
	eventId := req.EventID
	if userId == "" || eventId == "" {
		return &types.DeleteNotificationRes{}, errors.New("用户ID和事件ID不能为空")
	}

	var row notification_models.NotificationInbox
	if err = l.svcCtx.DB.WithContext(l.ctx).
		Where("user_id = ? AND event_id = ?", userId, eventId).
		Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &types.DeleteNotificationRes{Success: false}, nil
		}
		return nil, err
	}

	nextVersion := l.svcCtx.VersionGen.GetNextVersion(notification_models.VersionScopeInboxPerUser, "user_id", userId)
	if nextVersion == -1 {
		return nil, errors.New("生成收件箱版本失败")
	}

	if err = l.svcCtx.DB.WithContext(l.ctx).Model(&notification_models.NotificationInbox{}).
		Where("id = ?", row.ID).
		Updates(map[string]interface{}{
			"is_deleted": true,
			"version":    nextVersion,
		}).Error; err != nil {
		l.logger.Error(model.LogMsg{Text: "删除通知失败", Data: map[string]interface{}{"userId": userId, "eventId": eventId, "err": err.Error()}})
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

	resp = &types.DeleteNotificationRes{Success: true}
	l.logger.Info(model.LogMsg{
		Text: "通知删除成功",
		Data: map[string]interface{}{"userId": userId, "eventId": eventId, "version": nextVersion},
	})
	return resp, nil
}
