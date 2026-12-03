package handler

import (
	"beaver/app/datasync/datasync_api/internal/logic/sync"
	"beaver/app/datasync/datasync_api/internal/svc"
	"beaver/app/datasync/datasync_api/internal/types"
	"beaver/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetSyncChatMessagesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetSyncChatMessagesReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewGetSyncChatMessagesLogic(r.Context(), svcCtx)
		resp, err := l.GetSyncChatMessages(&req)
		response.Response(r, w, resp, err)
	}
}
