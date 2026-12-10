package governance

import (
	"micro-service-template/apps/client/internal/logic/governance"
	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"
	"micro-service-template/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func HistogramVecHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.HistogramVecReq
		if err := httpx.Parse(r, &req); err != nil {
			response.WithParameterError(w, err)
			return
		}

		l := governance.NewHistogramVecLogic(r.Context(), svcCtx)
		err := l.HistogramVec(&req)
		response.Response(w, nil, err)
	}
}
