package handler

import (
	"beaver/app/account/account_api/internal/logic/user"
	"beaver/app/account/account_api/internal/svc"
	"beaver/app/account/account_api/internal/types"
	"beaver/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func UpdateUserSettingsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateUserSettingsReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewUpdateUserSettingsLogic(r.Context(), svcCtx)
		resp, err := l.UpdateUserSettings(&req)
		response.Response(r, w, resp, err)
	}
}
