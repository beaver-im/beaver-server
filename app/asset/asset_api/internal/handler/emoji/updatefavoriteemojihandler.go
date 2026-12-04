package handler

import (
	"beaver/app/asset/asset_api/internal/logic/emoji"
	"beaver/app/asset/asset_api/internal/svc"
	"beaver/app/asset/asset_api/internal/types"
	"beaver/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func UpdateFavoriteEmojiHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateFavoriteEmojiReq
		if err := httpx.Parse(r, &req); err != nil {
			response.Response(r, w, nil, err)
			return
		}

		l := logic.NewUpdateFavoriteEmojiLogic(r.Context(), svcCtx)
		resp, err := l.UpdateFavoriteEmoji(&req)
		response.Response(r, w, resp, err, "操作成功")
	}
}
