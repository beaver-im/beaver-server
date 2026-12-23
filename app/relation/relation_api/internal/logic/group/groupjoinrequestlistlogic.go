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

	accttypes "beaver/app/account/account_rpc/pb"
	"beaver/app/relation/relation_api/internal/svc"
	"beaver/app/relation/relation_api/internal/types"
	group_models "beaver/app/relation/relation_models/group"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
)

type GroupJoinRequestListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 获取入群申请列表（我管理的群 + 我发出的申请）
func NewGroupJoinRequestListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GroupJoinRequestListLogic {
	return &GroupJoinRequestListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("group_join_request_list", ctx),
	}
}

func (l *GroupJoinRequestListLogic) GroupJoinRequestList(req *types.GroupJoinRequestListReq) (resp *types.GroupJoinRequestListRes, err error) {
	// 设置默认分页参数
	page := req.Page
	if page <= 0 {
		page = 1
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	offset := (page - 1) * limit

	// 先获取用户管理的群组ID列表（作为群主或管理员）
	var managedGroupIDs []string
	err = l.svcCtx.DB.Model(&group_models.GroupMemberModel{}).
		Where("user_id = ? AND role IN (1, 2)", req.UserID).
		Pluck("group_id", &managedGroupIDs).Error
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "获取用户管理的群组失败", Data: map[string]any{"userId": req.UserID, "err": err.Error()}})
		return nil, err
	}

	query := l.svcCtx.DB.Model(&group_models.GroupJoinRequestModel{})
	if len(managedGroupIDs) > 0 {
		query = query.Where("group_id IN (?) OR applicant_user_id = ?", managedGroupIDs, req.UserID)
	} else {
		query = query.Where("applicant_user_id = ?", req.UserID)
	}

	var requests []group_models.GroupJoinRequestModel
	err = query.Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&requests).Error
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "查询群组申请列表失败", Data: map[string]any{"userId": req.UserID, "err": err.Error()}})
		return nil, err
	}

	countQuery := l.svcCtx.DB.Model(&group_models.GroupJoinRequestModel{})
	if len(managedGroupIDs) > 0 {
		countQuery = countQuery.Where("group_id IN (?) OR applicant_user_id = ?", managedGroupIDs, req.UserID)
	} else {
		countQuery = countQuery.Where("applicant_user_id = ?", req.UserID)
	}
	var total int64
	err = countQuery.Count(&total).Error
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "获取群组申请总数失败", Data: map[string]any{"userId": req.UserID, "err": err.Error()}})
		return nil, err
	}

	groupIDs := make([]string, 0, len(requests))
	groupIDSet := make(map[string]bool, len(requests))
	for _, request := range requests {
		if request.GroupID != "" && !groupIDSet[request.GroupID] {
			groupIDs = append(groupIDs, request.GroupID)
			groupIDSet[request.GroupID] = true
		}
	}
	groupNameMap := make(map[string]string, len(groupIDs))
	if len(groupIDs) > 0 {
		var groups []group_models.GroupModel
		if err = l.svcCtx.DB.Select("group_id, title").Where("group_id IN (?)", groupIDs).Find(&groups).Error; err != nil {
			l.logger.Error(model.LogMsg{Text: "查询群组信息失败", Data: map[string]any{"userId": req.UserID, "err": err.Error()}})
			return nil, err
		}
		for _, group := range groups {
			groupNameMap[group.GroupID] = group.Title
		}
	}

	// 申请者信息
	userIds := make([]string, 0, len(requests))
	userIdSet := make(map[string]bool, len(requests))
	for _, request := range requests {
		if request.ApplicantUserID != "" && !userIdSet[request.ApplicantUserID] {
			userIds = append(userIds, request.ApplicantUserID)
			userIdSet[request.ApplicantUserID] = true
		}
	}
	userInfoMap := make(map[string]*accttypes.UserInfo)
	if len(userIds) > 0 {
		userListResp, rpcErr := l.svcCtx.UserRpc.UserListInfo(l.ctx, &accttypes.UserListInfoReq{
			UserIdList: userIds,
		})
		if rpcErr != nil {
			l.logger.Error(model.LogMsg{Text: "批量获取用户信息失败", Data: map[string]any{"userId": req.UserID, "err": rpcErr.Error()}})
		} else {
			userInfoMap = userListResp.UserInfo
		}
	}

	// 转换为响应格式
	requestItems := make([]types.GroupJoinRequestItem, 0, len(requests))
	for _, request := range requests {
		applicantName := ""
		applicantAvatar := ""
		if userInfo, exists := userInfoMap[request.ApplicantUserID]; exists && userInfo != nil {
			applicantName = userInfo.NickName
			applicantAvatar = userInfo.Avatar
		}
		requestItems = append(requestItems, types.GroupJoinRequestItem{
			RequestID:       request.ID,
			GroupID:         request.GroupID,
			GroupName:       groupNameMap[request.GroupID],
			ApplicantID:     request.ApplicantUserID,
			ApplicantName:   applicantName,
			ApplicantAvatar: applicantAvatar,
			Message:         request.Message,
			Status:          request.Status,
			CreatedAt:       time.Time(request.CreatedAt).Unix(),
			Version:         request.Version,
		})
	}

	resp = &types.GroupJoinRequestListRes{
		List:  requestItems,
		Count: total,
	}

	l.logger.Info(model.LogMsg{Text: "获取群组申请列表完成", Data: map[string]interface{}{"userId": req.UserID, "count": len(requestItems)}})
	return resp, nil
}
