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
	"errors"
	"time"

	"beaver/app/relation/relation_api/internal/svc"
	"beaver/app/relation/relation_api/internal/types"
	friend_models "beaver/app/relation/relation_models/friend"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type GetFriendsListByUuidsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 批量获取好友数据（通过ID）
func NewGetFriendsListByUuidsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendsListByUuidsLogic {
	return &GetFriendsListByUuidsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("get_friends_list_by_uuids", ctx),
	}
}

func (l *GetFriendsListByUuidsLogic) GetFriendsListByUuids(req *types.GetFriendsListByUuidsReq) (resp *types.GetFriendsListByUuidsRes, err error) {
	if req.UserID == "" {
		return nil, errors.New("用户ID不能为空")
	}
	if len(req.FriendIDs) == 0 {
		return &types.GetFriendsListByUuidsRes{
			Friends: []types.FriendByUuid{},
		}, nil
	}

	// 仅返回当前用户参与的好友关系，防止跨用户读取备注等信息
	var friends []friend_models.FriendModel
	err = l.svcCtx.DB.
		Where("friend_id IN (?)", req.FriendIDs).
		Where("(send_user_id = ? OR rev_user_id = ?)", req.UserID, req.UserID).
		Find(&friends).Error
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "查询好友信息失败", Data: map[string]any{"ids": req.FriendIDs, "err": err.Error()}})
		return nil, err
	}

	l.logger.Info(model.LogMsg{Text: "批量查询好友信息", Data: map[string]interface{}{"count": len(friends)}})

	// 转换为响应格式
	var friendsList []types.FriendByUuid
	for _, friend := range friends {
		friendsList = append(friendsList, types.FriendByUuid{
			FriendID:       friend.FriendID,
			SendUserID:     friend.SendUserID,
			RevUserID:      friend.RevUserID,
			SendUserNotice: friend.SendUserNotice,
			RevUserNotice:  friend.RevUserNotice,
			Source:         friend.Source,
			IsDeleted:      friend.IsDeleted,
			Version:        friend.Version,
			CreatedAt:      time.Time(friend.CreatedAt).UnixMilli(),
			UpdatedAt:      time.Time(friend.UpdatedAt).UnixMilli(),
		})
	}

	return &types.GetFriendsListByUuidsRes{
		Friends: friendsList,
	}, nil
}
