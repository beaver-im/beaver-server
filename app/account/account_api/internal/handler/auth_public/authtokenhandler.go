package handler

import (
	"net/http"

	logic "beaver/app/account/account_api/internal/logic/auth_public"
	"beaver/app/account/account_api/internal/svc"
	"beaver/app/account/account_api/internal/types"
	"beaver/common/response"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// AuthTokenHandler auth 秘钥签发（client_credentials）。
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
