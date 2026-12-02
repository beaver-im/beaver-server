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

package chat

import (
	"context"

	"beaver/app/message/message_api/internal/svc"
	"beaver/app/message/message_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "beaver/utils/beaverlog"
)

// goctl 会把 logx 写进 imports，占位避免未使用导入。
var _ = logx.WithContext

type NewChatTopicLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 在当前会话开启新话题（话题 = AI 上下文边界，下一条消息起生效）
func NewNewChatTopicLogic(ctx context.Context, svcCtx *svc.ServiceContext) *NewChatTopicLogic {
	return &NewChatTopicLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("NewChatTopic", ctx),
	}
}

func (l *NewChatTopicLogic) NewChatTopic(req *types.NewChatTopicReq) (resp *types.NewChatTopicRes, err error) {
	// todo: add your logic here and delete this line

	return
}
