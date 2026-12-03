package handler

import (
	"beaver/app/message/message_api/internal/logic/chat"
	"beaver/app/message/message_api/internal/svc"
	"beaver/app/message/message_api/internal/types"
	"beaver/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func MuteChatHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MuteChatReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewMuteChatLogic(r.Context(), svcCtx)
		resp, err := l.MuteChat(&req)
		response.Response(r, w, resp, err)
	}
}
