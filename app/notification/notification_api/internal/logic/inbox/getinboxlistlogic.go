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
	"time"

	"beaver/app/notification/notification_api/internal/svc"
	"beaver/app/notification/notification_api/internal/types"
	notification_models "beaver/app/notification/notification_models/notification"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type GetInboxListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 按用户拉取最近通知：服务端为权威数据源，一次 join 出收件箱 + 事件明细。
// 游标分页（beforeId + 自增主键倒序），新通知写入不会导致翻页重复或漏条。
// 通知域只返回只读提醒，可操作申请的业务状态由 relation 域接口负责。
func NewGetInboxListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetInboxListLogic {
	return &GetInboxListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("get_inbox_list", ctx),
	}
}

type inboxListRow struct {
	ID         int64      `gorm:"column:id"`
	EventID    string     `gorm:"column:event_id"`
	EventType  string     `gorm:"column:event_type"`
	Category   string     `gorm:"column:category"`
	Version    int64      `gorm:"column:version"`
	IsRead     bool       `gorm:"column:is_read"`
	ReadAt     *time.Time `gorm:"column:read_at"`
	Status     int8       `gorm:"column:status"`
	IsDeleted  bool       `gorm:"column:is_deleted"`
	Silent     bool       `gorm:"column:silent"`
	CreatedAt  time.Time  `gorm:"column:created_at"`
	UpdatedAt  time.Time  `gorm:"column:updated_at"`
	Payload    string     `gorm:"column:payload"`
	FromUserID string     `gorm:"column:from_user_id"`
	TargetID   string     `gorm:"column:target_id"`
	TargetType string     `gorm:"column:target_type"`
}

func (l *GetInboxListLogic) GetInboxList(req *types.GetInboxListReq) (resp *types.GetInboxListRes, err error) {
	resp = &types.GetInboxListRes{Items: []types.NotificationListItem{}}

	if req.UserID == "" {
		return resp, nil
	}

	cats := req.Categories
	if len(cats) == 0 {
		cats = []string{notification_models.CategoryMoment}
	} else {
		filtered := make([]string, 0, len(cats))
		for _, cat := range cats {
			if cat == notification_models.CategoryMoment {
				filtered = append(filtered, cat)
			}
		}
		cats = filtered
	}
	if len(cats) == 0 {
		return resp, nil
	}

	limit := int(req.Limit)
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	beforeID := req.BeforeID
	if beforeID < 0 {
		beforeID = 0
	}

	query := l.svcCtx.DB.WithContext(l.ctx).
		Table("notification_inboxes AS i").
		Select(`i.id, i.event_id, i.event_type, i.category, i.version, i.is_read, i.read_at,
			i.status, i.is_deleted, i.silent,
			i.created_at, i.updated_at,
			e.payload, e.from_user_id, e.target_id, e.target_type`).
		Joins("JOIN notification_events AS e ON e.event_id = i.event_id").
		Where("i.user_id = ? AND i.category IN ? AND i.is_deleted = ? AND i.status = ? AND e.status = ?",
			req.UserID, cats, false, 1, 1)
	if beforeID > 0 {
		query = query.Where("i.id < ?", beforeID)
	}

	// 多取一条判断 hasMore，不额外 count
	var rows []inboxListRow
	err = query.Order("i.id DESC").Limit(limit + 1).Scan(&rows).Error
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "拉取最近通知列表失败",
			Data: map[string]any{"userId": req.UserID, "err": err.Error()},
		})
		return nil, err
	}

	resp.HasMore = len(rows) > limit
	if resp.HasMore {
		rows = rows[:limit]
	}
	if len(rows) == 0 {
		return resp, nil
	}

	// 分类已读水位：游标版本 >= 收件箱行版本视为已读
	var cursors []notification_models.NotificationRead
	if err = l.svcCtx.DB.WithContext(l.ctx).
		Where("user_id = ? AND category IN ?", req.UserID, cats).
		Find(&cursors).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "查询通知已读游标失败",
			Data: map[string]any{"userId": req.UserID, "err": err.Error()},
		})
		return nil, err
	}
	cursorVersion := make(map[string]int64, len(cursors))
	for _, c := range cursors {
		cursorVersion[c.Category] = c.Version
	}

	for _, row := range rows {
		var readAt int64
		if row.ReadAt != nil {
			readAt = row.ReadAt.UnixMilli()
		}
		isRead := row.IsRead || row.Version <= cursorVersion[row.Category]
		resp.Items = append(resp.Items, types.NotificationListItem{
			ID:         row.ID,
			EventID:    row.EventID,
			EventType:  row.EventType,
			Category:   row.Category,
			Version:    row.Version,
			IsRead:     isRead,
			ReadAt:     readAt,
			Status:     int32(row.Status),
			IsDeleted:  row.IsDeleted,
			Silent:     row.Silent,
			Payload:    row.Payload,
			FromUserID: row.FromUserID,
			TargetID:   row.TargetID,
			TargetType: row.TargetType,
			CreatedAt:  row.CreatedAt.UnixMilli(),
			UpdatedAt:  row.UpdatedAt.UnixMilli(),
		})
	}
	resp.NextCursor = rows[len(rows)-1].ID

	return resp, nil
}
