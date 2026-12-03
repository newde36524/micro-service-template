package demo

import (
	"micro-service-template/apps/client/internal/logic/demo"
	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"
	"micro-service-template/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func DemoPingHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DemoPingReq
		if err := httpx.Parse(r, &req); err != nil {
			response.WithParameterError(w, err)
			return
		}

		l := demo.NewDemoPingLogic(r.Context(), svcCtx)
		resp, err := l.DemoPing(&req)
		response.Response(w, resp, err)
	}
}
