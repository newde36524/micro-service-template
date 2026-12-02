package demo

import (
	"micro-service-template/apps/admin/internal/logic/demo"
	"micro-service-template/apps/admin/internal/svc"
	"micro-service-template/apps/admin/internal/types"
	"micro-service-template/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func UserAddHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UserAddReq
		if err := httpx.Parse(r, &req); err != nil {
			response.WithParameterError(w, err)
			return
		}

		l := demo.NewUserAddLogic(r.Context(), svcCtx)
		resp, err := l.UserAdd(&req)
		response.Response(w, resp, err)
	}
}
