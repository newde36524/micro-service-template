package governance

import (
	"micro-service-template/apps/client/internal/logic/governance"
	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/common/response"
	"net/http"
)

func BreakerHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := governance.NewBreakerLogic(r.Context(), svcCtx)
		err := l.Breaker()
		response.Response(w, nil, err)
	}
}
