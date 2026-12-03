package handler

import (
	"beaver/app/push/push_api/internal/logic/realtime"
	"beaver/app/push/push_api/internal/svc"
	"beaver/app/push/push_api/internal/types"
	"beaver/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func PushToUsersHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PushToUsersReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewPushToUsersLogic(r.Context(), svcCtx)
		resp, err := l.PushToUsers(&req)
		response.Response(r, w, resp, err)
	}
}
