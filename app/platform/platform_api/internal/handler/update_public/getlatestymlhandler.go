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

package handler

import (
	"net/http"

	logic "beaver/app/platform/platform_api/internal/logic/update_public"
	"beaver/app/platform/platform_api/internal/svc"
	"beaver/app/platform/platform_api/internal/types"
	beaverlog "beaver/utils/beaverlog"
	"beaver/utils/beaverlog/model"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// GetLatestYmlHandler 刻意绕过 goctl 生成的 response.Response：
// electron-updater 只接受 text/yaml 正文，且以 404 表示无更新，JSON 包装会破坏 latest.yml 契约。
// 该例外仅限本接口；路由与请求解析仍由 goctl 生成，重新生成后只需恢复本函数体。
func GetLatestYmlHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetLatestYmlReq
		if err := httpx.Parse(r, &req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		l := logic.NewGetLatestYmlLogic(r.Context(), svcCtx)
		yml, err := l.GetLatestYml(&req)
		if err != nil {
			logger := beaverlog.New("get_latest_yml_handler", r.Context())
			logger.Error(model.LogMsg{Text: "生成更新源失败", Data: map[string]any{
				"appId": req.AppID, "archId": req.ArchID, "err": err.Error(),
			}})
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		if yml == "" {
			// electron-updater 语义：404 = 当前无可用更新。
			w.WriteHeader(http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "text/yaml; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(yml))
	}
}
