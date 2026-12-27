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

type GetFriendVerifiesListByIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 批量获取好友验证数据（通过ID）
func NewGetFriendVerifiesListByIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFriendVerifiesListByIdsLogic {
	return &GetFriendVerifiesListByIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("get_friend_verifies_list_by_ids", ctx),
	}
}

func (l *GetFriendVerifiesListByIdsLogic) GetFriendVerifiesListByIds(req *types.GetFriendVerifiesListByIdsReq) (resp *types.GetFriendVerifiesListByIdsRes, err error) {
	if req.UserID == "" {
		return nil, errors.New("用户ID不能为空")
	}
	if len(req.VerifyIDs) == 0 {
		return &types.GetFriendVerifiesListByIdsRes{
			FriendVerifies: []types.FriendVerifyByID{},
		}, nil
	}

	// 仅返回当前用户作为发送方或接收方的验证记录，防止跨用户读取
	var friendVerifies []friend_models.FriendVerifyModel
	err = l.svcCtx.DB.
		Where("verify_id IN (?)", req.VerifyIDs).
		Where("(send_user_id = ? OR rev_user_id = ?)", req.UserID, req.UserID).
		Find(&friendVerifies).Error
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "查询好友验证信息失败", Data: map[string]any{"ids": req.VerifyIDs, "err": err.Error()}})
		return nil, err
	}

	l.logger.Info(model.LogMsg{Text: "批量查询好友验证信息", Data: map[string]interface{}{"count": len(friendVerifies)}})

	// 转换为响应格式
	var friendVerifiesList []types.FriendVerifyByID
	for _, verify := range friendVerifies {
		friendVerifiesList = append(friendVerifiesList, types.FriendVerifyByID{
			VerifyID:   verify.VerifyID,
			SendUserID: verify.SendUserID,
			RevUserID:  verify.RevUserID,
			SendStatus: int32(verify.SendStatus),
			RevStatus:  int32(verify.RevStatus),
			Message:    verify.Message,
			Source:     verify.Source,
			Version:    verify.Version,
			CreatedAt:  time.Time(verify.CreatedAt).UnixMilli(),
			UpdatedAt:  time.Time(verify.UpdatedAt).UnixMilli(),
		})
	}

	return &types.GetFriendVerifiesListByIdsRes{
		FriendVerifies: friendVerifiesList,
	}, nil
}
