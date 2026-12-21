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
 */

package logic

import (
	"context"
	"encoding/json"
	"fmt"

	"beaver/app/account/account_api/internal/svc"
	"beaver/app/account/account_api/internal/types"
	accttypes "beaver/app/account/account_rpc/pb"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/device"

	"github.com/go-redis/redis"
)

type QrcodeStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewQrcodeStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QrcodeStatusLogic {
	return &QrcodeStatusLogic{
		ctx:    ctx,
		logger: beaverlog.New("qrcode_status", ctx),
		svcCtx: svcCtx,
	}
}

func (l *QrcodeStatusLogic) QrcodeStatus(req *types.QrcodeStatusReq, client device.ClientIdentity) (*types.QrcodeStatusRes, error) {
	key := fmt.Sprintf(QrcodeKeyFmt, req.Token)
	sessionStr, err := l.svcCtx.Redis.Get(key).Result()
	if err == redis.Nil {
		return &types.QrcodeStatusRes{Status: QrcodeStatusExpired}, nil
	}
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "二维码状态读取失败",
			Data: map[string]any{"err": err.Error()},
		})
		return nil, fmt.Errorf("服务内部异常")
	}

	var session QrcodeSession
	if err = json.Unmarshal([]byte(sessionStr), &session); err != nil {
		l.logger.Error(model.LogMsg{
			Text: "二维码会话解析失败",
			Data: map[string]any{"err": err.Error()},
		})
		return nil, fmt.Errorf("服务内部异常")
	}
	if session.Status == QrcodeStatusPending {
		return &types.QrcodeStatusRes{Status: QrcodeStatusPending}, nil
	}
	if session.Status != QrcodeStatusConfirmed {
		return &types.QrcodeStatusRes{Status: QrcodeStatusExpired}, nil
	}

	infoRes, err := l.svcCtx.UserRpc.UserInfo(l.ctx, &accttypes.UserInfoReq{UserID: session.ScannedUserID})
	if err != nil || infoRes.UserInfo == nil {
		l.logger.Error(model.LogMsg{
			Text: "扫码用户查询失败",
			Data: map[string]any{"userId": session.ScannedUserID},
		})
		return nil, fmt.Errorf("用户不存在")
	}
	user := infoRes.UserInfo

	jwtExpireSeconds := QrcodeTokenExpireHours * 3600
	token, err := bindUserLogin(
		l.svcCtx.DB, l.svcCtx.Redis,
		user.UserId, user.NickName, req.DeviceID, req.ClientIP, client,
		l.svcCtx.Config.Auth.User.AccessSecret, jwtExpireSeconds,
		map[string]interface{}{"source": session.Source},
	)
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "扫码登录签发会话失败",
			Data: map[string]any{"userId": user.UserId, "err": err.Error()},
		})
		return nil, fmt.Errorf("服务内部异常")
	}
	touchCredentialLogin(l.svcCtx.DB, user.UserId)

	l.svcCtx.Redis.Del(key)

	l.logger.Info(model.LogMsg{
		Text: "扫码登录成功",
		Data: map[string]any{
			"userId":      user.UserId,
			"deviceGroup": client.Slot,
			"source":      session.Source,
		},
	})

	return &types.QrcodeStatusRes{
		Status: QrcodeStatusConfirmed,
		Token:  token,
		UserID: user.UserId,
		Source: session.Source,
	}, nil
}
