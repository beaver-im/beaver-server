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

package eventlogic

import (
	pushcli "beaver/remote/push"
	"context"
	"errors"

	notification_models "beaver/app/notification/notification_models/notification"
	"beaver/app/notification/notification_rpc/internal/svc"
	"beaver/app/notification/notification_rpc/pb"
	"beaver/common/wsEnum/wsCommandConst"
	"beaver/common/wsEnum/wsTypeConst"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"github.com/google/uuid"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type PushEventLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewPushEventLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PushEventLogic {
	return &PushEventLogic{
		ctx:    ctx,
		logger: beaverlog.New("push_event", ctx),
		svcCtx: svcCtx,
	}
}

func (l *PushEventLogic) PushEvent(in *pb.PushEventReq) (*pb.PushEventRes, error) {
	if len(in.ToUserIds) == 0 {
		return nil, errors.New("to_user_ids 不能为空")
	}
	if in.EventType == "" || in.Category == "" {
		return nil, errors.New("event_type 和 category 不能为空")
	}

	// 幂等：同一事件类型下 dedup_hash 相同直接返回已有事件，避免重试/重复点击产生多条通知。
	// 并发下的唯一性由 uk_event_dedup(event_type, dedup_hash) 保证，这里的查询只是快路径。
	var dedupHash *string
	if in.DedupHash != "" {
		dedupHash = &in.DedupHash
		var existing notification_models.NotificationEvent
		if err := l.svcCtx.DB.WithContext(l.ctx).
			Where("event_type = ? AND dedup_hash = ?", in.EventType, in.DedupHash).
			Take(&existing).Error; err == nil {
			return &pb.PushEventRes{EventId: existing.EventID, Version: existing.Version}, nil
		}
	}

	eventID := uuid.NewString()

	// 生成事件版本（全局）
	eventVersion := l.svcCtx.VersionGen.GetNextVersion(notification_models.VersionScopeEventGlobal, "", "")
	if eventVersion == -1 {
		return nil, errors.New("生成事件版本失败")
	}

	// 记录每个收件人实际写入的收件箱版本，WS 推送复用同一版本号，
	// 避免推送版本与落库版本不一致导致客户端重复拉取或漏拉。
	inboxVersions := make(map[string]int64, len(in.ToUserIds))
	dedupUserIDs := make([]string, 0, len(in.ToUserIds))
	for _, uid := range in.ToUserIds {
		if _, ok := inboxVersions[uid]; ok {
			continue
		}
		dedupUserIDs = append(dedupUserIDs, uid)
	}

	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		ev := &notification_models.NotificationEvent{
			EventID:    eventID,
			EventType:  in.EventType,
			Category:   in.Category,
			Version:    eventVersion,
			TargetType: in.TargetType,
			Payload:    datatypes.JSON([]byte(in.PayloadJson)),
			Priority:   5,
			Status:     1,
			DedupHash:  dedupHash,
		}
		if in.FromUserId != "" {
			ev.FromUserID = &in.FromUserId
		}
		if in.TargetId != "" {
			ev.TargetID = &in.TargetId
		}

		if err := tx.Create(ev).Error; err != nil {
			return err
		}

		inboxRows := make([]notification_models.NotificationInbox, 0, len(dedupUserIDs))
		for _, uid := range dedupUserIDs {
			// 针对用户的收件箱版本（按 user_id 递增）
			inboxVersion := l.svcCtx.VersionGen.GetNextVersion(notification_models.VersionScopeInboxPerUser, "user_id", uid)
			if inboxVersion == -1 {
				return errors.New("生成收件箱版本失败")
			}
			inboxVersions[uid] = inboxVersion

			inboxRows = append(inboxRows, notification_models.NotificationInbox{
				UserID:    uid,
				EventID:   eventID,
				EventType: in.EventType,
				Category:  in.Category,
				Version:   inboxVersion,
				IsRead:    false,
				ReadAt:    nil,
				Status:    1,
				Silent:    false,
			})
		}
		if len(inboxRows) > 0 {
			if err := tx.Create(&inboxRows).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		// 并发写入同一 dedup_hash 时，输的一方会撞唯一约束：回查已落库的事件按幂等成功返回。
		if dedupHash != nil {
			var existing notification_models.NotificationEvent
			if qErr := l.svcCtx.DB.WithContext(l.ctx).
				Where("event_type = ? AND dedup_hash = ?", in.EventType, in.DedupHash).
				Take(&existing).Error; qErr == nil {
				return &pb.PushEventRes{EventId: existing.EventID, Version: existing.Version}, nil
			}
		}
		return nil, err
	}

	// 异步通过 WS 通知收件人有新通知
	go func(toUsers []string, eventID string, eventVersion int64, versions map[string]int64) {
		var tableUpdates []map[string]interface{}

		eventUpdates := map[string]interface{}{
			"table": "notification_event",
			"data": []map[string]interface{}{
				{
					"version": eventVersion,
					"eventId": eventID,
				},
			},
		}
		tableUpdates = append(tableUpdates, eventUpdates)

		for _, uid := range toUsers {
			inboxVersion, ok := versions[uid]
			if !ok {
				continue
			}
			inboxUpdates := map[string]interface{}{
				"table":  "notification_inbox",
				"userId": uid,
				"data": []map[string]interface{}{
					{
						"version": inboxVersion,
						"eventId": eventID,
					},
				},
			}
			userTableUpdates := append([]map[string]interface{}{}, tableUpdates...)
			userTableUpdates = append(userTableUpdates, inboxUpdates)

			payload := map[string]interface{}{
				"command":  wsCommandConst.NOTIFICATION,
				"type":     wsTypeConst.NotificationReceive,
				"senderId": in.FromUserId,
				"targetId": uid,
				"body": map[string]interface{}{
					"tableUpdates": userTableUpdates,
				},
				"conversationId": "",
			}
			pushcli.SendRealtimeApi(context.Background(), "sync", payload)
		}
	}(dedupUserIDs, eventID, eventVersion, inboxVersions)

	l.logger.Info(model.LogMsg{
		Text: "通知事件推送成功",
		Data: map[string]interface{}{
			"eventId":   eventID,
			"eventType": in.EventType,
			"category":  in.Category,
			"count":     len(dedupUserIDs),
		},
	})

	return &pb.PushEventRes{
		EventId: eventID,
		Version: eventVersion,
	}, nil
}
