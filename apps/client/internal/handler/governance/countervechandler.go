package governance

import (
	"micro-service-template/apps/client/internal/logic/governance"
	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"
	"micro-service-template/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func CounterVecHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MetricVectorReq
		if err := httpx.Parse(r, &req); err != nil {
			response.WithParameterError(w, err)
			return
		}

		l := governance.NewCounterVecLogic(r.Context(), svcCtx)
		err := l.CounterVec(&req)
		response.Response(w, nil, err)
	}
}
