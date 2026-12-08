package handler

import (
	logic "beaver/app/account/account_api/internal/logic/asset"
	"beaver/app/account/account_api/internal/svc"
	"beaver/app/account/account_api/internal/types"
	"beaver/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetUploadTokenHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetUploadTokenReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewGetUploadTokenLogic(r.Context(), svcCtx)
		resp, err := l.GetUploadToken(&req)
		response.Response(r, w, resp, err)
	}
}
