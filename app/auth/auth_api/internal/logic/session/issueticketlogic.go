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

	"beaver/app/auth/auth_api/internal/svc"
	"beaver/app/auth/auth_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"
	"beaver/utils/jwts"
	"beaver/utils/s2s"

	"github.com/zeromicro/go-zero/core/logx"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type IssueTicketLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 签发外部票并注册会话（唯一签发口，登录/上传服务 S2S 调用）
func NewIssueTicketLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IssueTicketLogic {
	return &IssueTicketLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("IssueTicket", ctx),
	}
}

func (l *IssueTicketLogic) IssueTicket(req *types.IssueTicketReq) (resp *types.IssueTicketRes, err error) {
	if req.UserID == "" || req.TTL <= 0 {
		return nil, errors.New("签票参数不完整")
	}
	switch req.Audience {
	case jwts.AudienceUser, jwts.AudienceDeveloper, jwts.AudienceAdmin, jwts.AudienceUpload:
	default:
		return nil, errors.New("非法的票据受众")
	}

	// 签发授权：只认 S2S 中间件验签出的 clientID，按其授权表限定可签受众。
	principal := s2s.PrincipalFromContext(l.ctx)
	allowed := false
	for _, aud := range l.svcCtx.Config.Ticket.Issuers[principal] {
		if aud == req.Audience {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, errors.New("调用方无权签发该受众票据")
	}
	if maxTTL := l.svcCtx.Config.Ticket.MaxTTL[req.Audience]; maxTTL <= 0 || req.TTL > maxTTL {
		return nil, errors.New("票据有效期超出授权范围")
	}

	sid := ""
	if req.Audience != jwts.AudienceUpload {
		// 登录票必须绑定互踢槽位：缺槽位直接拒绝，不做任何回退。
		if req.Group == "" {
			return nil, errors.New("登录票缺少互踢槽位")
		}
		sid = jwts.NewSID()
	}
	ttl := time.Duration(req.TTL) * time.Second
	token, err := l.svcCtx.TicketSigner.Sign(jwts.JwtPayLoad{
		NickName: req.NickName,
		UserID:   req.UserID,
		DeviceID: req.DeviceID,
		SID:      sid,
	}, req.Audience, ttl)
	if err != nil {
		l.logger.Error(model.LogMsg{Text: "签发外部票失败", Data: map[string]any{
			"audience": req.Audience, "userId": req.UserID, "err": err.Error(),
		}})
		return nil, errors.New("签发外部票失败")
	}

	// 票尚未交付客户端，会话注册失败即整体失败；上传能力票不建会话。
	if sid != "" {
		if err = registerSession(l.ctx, l.svcCtx.Redis, req.Audience, sid, req.UserID, req.DeviceID, req.Group, ttl); err != nil {
			return nil, err
		}
	}

	return &types.IssueTicketRes{
		Token:    token,
		SID:      sid,
		ExpireAt: time.Now().Add(ttl).Unix(),
	}, nil
}
