package handler

import (
	"beaver/app/push/push_api/internal/logic/offline"
	"beaver/app/push/push_api/internal/svc"
	"beaver/app/push/push_api/internal/types"
	"beaver/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func PushOfflineHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PushOfflineReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewPushOfflineLogic(r.Context(), svcCtx)
		resp, err := l.PushOffline(&req)
		response.Response(r, w, resp, err)
	}
}
