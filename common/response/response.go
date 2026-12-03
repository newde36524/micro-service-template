package response

import (
	"net/http"

	"google.golang.org/grpc/status"

	"micro-service-template/common/xerr"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type Body struct {
	Code uint32      `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

func Response(w http.ResponseWriter, resp any, err error) {
	var body Body
	if err == nil {
		body.Code = xerr.OK
		body.Msg = "OK"
		body.Data = resp
		httpx.OkJson(w, body)
		return
	}

	errcode := xerr.SERVER_COMMON_ERROR
	errmsg := "当前网络异常，请稍后再试"
	causeErr := errors.Cause(err)                // err类型
	if e, ok := causeErr.(*xerr.CodeError); ok { //nolint:errorlint
		//业务强制用户需要重新登录了
		if e.GetErrCode() == xerr.Unauthorized {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		//自定义CodeError
		errcode = e.GetErrCode()
		errmsg = e.GetErrMsg()
	}
	if gstatus, ok := status.FromError(err); ok {
		grpcCode := uint32(gstatus.Code())
		errcode = grpcCode
		errmsg = gstatus.Message()
	}

	body.Code = errcode
	body.Msg = errmsg

	httpx.OkJson(w, body)
}

func WithParameterError(w http.ResponseWriter, err error) {
	var body Body
	body.Code = xerr.PARAM_ERROR
	body.Msg = err.Error()
	httpx.OkJson(w, body)
}
