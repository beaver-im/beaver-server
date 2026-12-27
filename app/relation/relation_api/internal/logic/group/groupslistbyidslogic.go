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

	"beaver/app/relation/relation_api/internal/svc"
	"beaver/app/relation/relation_api/internal/types"
	group_models "beaver/app/relation/relation_models/group"
	relationtypes "beaver/app/relation/relation_rpc/pb"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type GroupsListByIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 队间：按ID批量取群组（支持增量）
func NewGroupsListByIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupsListByIdsLogic {
	return &GroupsListByIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("GroupsListByIds", ctx),
	}
}

// GroupsListByIds 仅返回当前用户已加入的群组资料，防止跨用户读取。
func (l *GroupsListByIdsLogic) GroupsListByIds(req *types.GetGroupsListByIdsReq) (resp *types.GetGroupsListByIdsRes, err error) {
	if req.UserID == "" {
		return nil, errors.New("用户ID不能为空")
	}
	if len(req.GroupIDs) == 0 {
		return &types.GetGroupsListByIdsRes{Groups: []types.GroupListByID{}}, nil
	}

	var allowedGroupIDs []string
	err = l.svcCtx.DB.Model(&group_models.GroupMemberModel{}).
		Where("user_id = ? AND group_id IN (?) AND status = ?", req.UserID, req.GroupIDs, 1).
		Pluck("group_id", &allowedGroupIDs).Error
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "校验群成员身份失败", Data: map[string]any{"userId": req.UserID, "err": err.Error()}})
		return nil, err
	}
	if len(allowedGroupIDs) == 0 {
		return &types.GetGroupsListByIdsRes{Groups: []types.GroupListByID{}}, nil
	}

	rpcReq := &relationtypes.GetGroupsListByIdsReq{GroupIDs: allowedGroupIDs, Since: req.Since}
	rpcRes, err := l.svcCtx.GroupRpc.GetGroupsListByIds(l.ctx, rpcReq)
	if err != nil {
		return nil, err
	}
	tmp2 := make([]types.GroupListByID, 0, len(rpcRes.Groups))
	for _, it1 := range rpcRes.Groups {
		tmp2 = append(tmp2, types.GroupListByID{GroupID: it1.GroupID, Name: it1.Name, Avatar: it1.Avatar, Description: it1.Description, Version: it1.Version, CreatedAt: it1.CreatedAt, UpdatedAt: it1.UpdatedAt})
	}
	return &types.GetGroupsListByIdsRes{Groups: tmp2}, nil
}
