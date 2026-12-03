package handler

import (
	"net/http"

	"beaver/app/notification/notification_api/internal/logic/inbox"
	"beaver/app/notification/notification_api/internal/svc"
	"beaver/app/notification/notification_api/internal/types"
	"beaver/common/response"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetInboxListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetInboxListReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewGetInboxListLogic(r.Context(), svcCtx)
		resp, err := l.GetInboxList(&req)
		response.Response(r, w, resp, err)
	}
}
