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

	"beaver/app/notification/notification_api/internal/svc"
	"beaver/app/notification/notification_api/internal/types"
	notification_models "beaver/app/notification/notification_models/notification"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"gorm.io/gorm"
)

type GetUnreadSummaryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 获取未读汇总（红点）
func NewGetUnreadSummaryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUnreadSummaryLogic {
	return &GetUnreadSummaryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("get_unread_summary", ctx),
	}
}

// GetUnreadSummary 未读口径：收件箱行未单独标记已读，且版本高于该分类的已读水位。
// 用单调递增的 version 做水位，不依赖时间比较（避免时钟漂移与 DATETIME/时间戳混比）。
func (l *GetUnreadSummaryLogic) GetUnreadSummary(req *types.GetUnreadSummaryReq) (resp *types.GetUnreadSummaryRes, err error) {
	resp = &types.GetUnreadSummaryRes{Total: 0, ByCat: []types.CategoryUnreadItem{}}

	if req.UserID == "" {
		return resp, nil
	}

	cats := req.Categories
	if len(cats) == 0 && len(req.Scenes) > 0 {
		cats = req.Scenes
	}
	if len(cats) == 0 {
		cats = []string{notification_models.CategorySocial, notification_models.CategoryGroup, notification_models.CategoryMoment}
	}

	var cursors []notification_models.NotificationRead
	if err = l.svcCtx.DB.WithContext(l.ctx).
		Where("user_id = ? AND category IN ?", req.UserID, cats).
		Find(&cursors).Error; err != nil && err != gorm.ErrRecordNotFound {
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

	for _, category := range cats {
		var unreadCount int64
		query := l.svcCtx.DB.WithContext(l.ctx).
			Model(&notification_models.NotificationInbox{}).
			Where("user_id = ? AND category = ? AND is_read = ? AND is_deleted = ? AND status = ? AND version > ?",
				req.UserID, category, false, false, 1, cursorVersion[category])

		if err = query.Count(&unreadCount).Error; err != nil && err != gorm.ErrRecordNotFound {
			l.logger.Error(model.LogMsg{
				Text: "统计通知未读数失败",
				Data: map[string]any{"userId": req.UserID, "category": category, "err": err.Error()},
			})
			return nil, err
		}

		if unreadCount > 0 {
			resp.ByCat = append(resp.ByCat, types.CategoryUnreadItem{
				Category: category,
				Unread:   unreadCount,
			})
			resp.Total += unreadCount
		}
	}

	return resp, nil
}
