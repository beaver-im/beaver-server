package handler

import (
	"beaver/app/message/message_api/internal/logic/chat"
	"beaver/app/message/message_api/internal/svc"
	"beaver/app/message/message_api/internal/types"
	"beaver/common/response"
	"errors"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func DeleteMessagesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DeleteMessagesReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		if len(req.MessageIDs) == 0 {
			response.Response(r, w, nil, errors.New("messageIds不能为空"))
			return
		}
		if len(req.MessageIDs) > 100 {
			response.Response(r, w, nil, errors.New("单次最多批量删除100条消息"))
			return
		}

		l := logic.NewDeleteMessagesLogic(r.Context(), svcCtx)
		resp, err := l.DeleteMessages(&req)
		response.Response(r, w, resp, err)
	}
}
