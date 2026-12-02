package user

import (
	"micro-service-template/apps/client/internal/logic/user"
	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/common/response"
	"net/http"
)

func UserInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := user.NewUserInfoLogic(r.Context(), svcCtx)
		resp, err := l.UserInfo()
		response.Response(w, resp, err)
	}
}
