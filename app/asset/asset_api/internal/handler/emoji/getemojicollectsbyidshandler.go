package handler

import (
	"net/http"

	"beaver/app/asset/asset_api/internal/logic/emoji"
	"beaver/app/asset/asset_api/internal/svc"
	"beaver/app/asset/asset_api/internal/types"
	"beaver/common/response"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// 批量获取用户收藏的表情记录详情（同步用）
func GetEmojiCollectsByIdsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetEmojiCollectsByIdsReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewGetEmojiCollectsByIdsLogic(r.Context(), svcCtx)
		resp, err := l.GetEmojiCollectsByIds(&req)
		response.Response(r, w, resp, err)
	}
}
