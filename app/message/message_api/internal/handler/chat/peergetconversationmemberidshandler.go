package handler

import (
	"beaver/app/message/message_api/internal/logic/chat"
	"beaver/app/message/message_api/internal/svc"
	"beaver/app/message/message_api/internal/types"
	"beaver/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func PeerGetConversationMemberIdsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PeerGetConversationMemberIdsReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewPeerGetConversationMemberIdsLogic(r.Context(), svcCtx)
		resp, err := l.PeerGetConversationMemberIds(&req)
		response.Response(r, w, resp, err)
	}
}
