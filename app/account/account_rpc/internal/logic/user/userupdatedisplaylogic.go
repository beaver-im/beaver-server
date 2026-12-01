/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package userlogic

import (
	"context"
	"errors"
	"fmt"
	"time"

	user_models "beaver/app/account/account_models/user"
	"beaver/app/account/account_rpc/internal/svc"
	"beaver/app/account/account_rpc/pb"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"gorm.io/gorm"
)

type UserUpdateDisplayLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewUserUpdateDisplayLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserUpdateDisplayLogic {
	return &UserUpdateDisplayLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("user_update_display", ctx),
	}
}

func (l *UserUpdateDisplayLogic) UserUpdateDisplay(in *pb.UserUpdateDisplayReq) (*pb.UserUpdateDisplayRes, error) {
	if in.UserId == "" {
		return nil, errors.New("userId 不能为空")
	}
	if in.NickName == "" && in.Avatar == "" {
		return &pb.UserUpdateDisplayRes{}, nil
	}

	var user user_models.UserModel
	if err := l.svcCtx.DB.Where("user_id = ?", in.UserId).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		l.logger.Error(model.LogMsg{
			Text: "查询用户失败",
			Data: map[string]any{"userId": in.UserId, "err": err.Error()},
		})
		return nil, err
	}

	updates := map[string]interface{}{}
	if in.NickName != "" {
		updates["nick_name"] = in.NickName
	}
	if in.Avatar != "" {
		updates["avatar"] = in.Avatar
	}

	version := l.svcCtx.VersionGen.GetNextVersion("users", "user_id", in.UserId)
	if version == -1 {
		return nil, errors.New("获取用户版本号失败")
	}
	updates["version"] = version

	if err := l.svcCtx.DB.Model(&user).Updates(updates).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "更新用户展示信息失败",
			Data: map[string]any{"userId": in.UserId, "err": err.Error()},
		})
		return nil, err
	}

	l.recordUserChangeLog(in.UserId, version, updates)
	l.logger.Info(model.LogMsg{
		Text: "更新用户展示信息成功",
		Data: map[string]interface{}{"userId": in.UserId, "version": version},
	})

	return &pb.UserUpdateDisplayRes{Version: version}, nil
}

func (l *UserUpdateDisplayLogic) recordUserChangeLog(userID string, version int64, updateFields map[string]interface{}) {
	changeLogs := make([]user_models.UserChangeLogModel, 0, len(updateFields))
	now := time.Now().Unix()
	for field, newValue := range updateFields {
		if field == "version" {
			continue
		}
		changeType := field
		switch field {
		case "nick_name":
			changeType = "nickName"
		case "avatar":
			changeType = "avatar"
		}
		changeLogs = append(changeLogs, user_models.UserChangeLogModel{
			UserID:     userID,
			ChangeType: changeType,
			NewValue:   fmt.Sprintf("%v", newValue),
			ChangeTime: now,
			Version:    version,
		})
	}
	if len(changeLogs) == 0 {
		return
	}
	if err := l.svcCtx.DB.Create(&changeLogs).Error; err != nil {
		l.logger.Error(model.LogMsg{
			Text: "记录用户展示变更日志失败",
			Data: map[string]any{"userId": userID, "err": err.Error()},
		})
	}
}
