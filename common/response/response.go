package response

import (
	"net/http"

	"micro-service-template/common/xerr"

	"google.golang.org/grpc/status"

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

	errcode := xerr.GLOBALERROR
	errmsg := "当前网络异常，请稍后再试"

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
