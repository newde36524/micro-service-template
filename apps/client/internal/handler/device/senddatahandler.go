package device

import (
	"micro-service-template/apps/client/internal/logic/device"
	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"
	"micro-service-template/common/response"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func SendDataHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SendDataReq
		if err := httpx.Parse(r, &req); err != nil {
			response.WithParameterError(w, err)
			return
		}

		l := device.NewSendDataLogic(r.Context(), svcCtx)
		resp, err := l.SendData(&req)
		response.Response(w, resp, err)
	}
}
