package handler

import (
	"net/http"

	"beaver/app/asset/asset_api/internal/logic/emoji"
	"beaver/app/asset/asset_api/internal/svc"
	"beaver/app/asset/asset_api/internal/types"
	"beaver/common/response"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// 批量获取表情包详情（用于数据同步）
func GetEmojiPackagesByIdsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetEmojiPackagesByIdsReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewGetEmojiPackagesByIdsLogic(r.Context(), svcCtx)
		resp, err := l.GetEmojiPackagesByIds(&req)
		response.Response(r, w, resp, err)
	}
}
