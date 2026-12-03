package handler

import (
	"net/http"

	logic "beaver/app/asset/asset_api/internal/logic/auth_public"
	"beaver/app/asset/asset_api/internal/svc"
	"beaver/app/asset/asset_api/internal/types"
	"beaver/common/response"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func AuthTokenHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AuthTokenReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewAuthTokenLogic(r.Context(), svcCtx)
		resp, err := l.AuthToken(&req)
		response.Response(r, w, resp, err)
	}
}
