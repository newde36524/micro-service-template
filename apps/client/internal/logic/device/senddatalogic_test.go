package device

import (
	"context"
	"strings"
	"testing"

	"micro-service-template/apps/client/internal/svc"
	"micro-service-template/apps/client/internal/types"
	"micro-service-template/apps/listener/client/listener"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type stub struct {
	listener.Listener
	ctx    context.Context
	code   codes.Code
	called bool
}

// SendData 记录请求并模拟指定 RPC 状态。
func (s *stub) SendData(ctx context.Context, in *listener.SendDataRequest, _ ...grpc.CallOption) (*listener.SendDataResponse, error) {
	s.called = true
	if ctx != s.ctx || in.DeviceId != "A" || in.Data != "ON" {
		return nil, status.Error(codes.Unknown, "bad request")
	}
	return &listener.SendDataResponse{Accepted: true}, status.Error(s.code, "test")
}

// TestSendData 校验参数拦截、上下文和错误映射。
func TestSendData(t *testing.T) {
	s := &stub{ctx: t.Context()}
	l := NewSendDataLogic(s.ctx, &svc.ServiceContext{ListenerRPC: s})
	for _, r := range []*types.SendDataReq{{DeviceId: "!", Data: "ON"}, {DeviceId: "A"}} {
		if _, e := l.SendData(r); e == nil || s.called {
			t.Fatal("invalid request forwarded")
		}
	}
	for code, msg := range map[codes.Code]string{codes.OK: "", codes.NotFound: "设备离线", codes.Internal: "写入提交失败", codes.Unavailable: "设备服务不可用", codes.InvalidArgument: "正文非法"} {
		s.code = code
		out, e := l.SendData(&types.SendDataReq{DeviceId: "A", Data: "ON"})
		if code == codes.OK {
			if e != nil || !out.Accepted {
				t.Fatal(e)
			}
			continue
		}
		if e == nil || !strings.Contains(e.Error(), msg) {
			t.Fatalf("%v: %v", code, e)
		}
	}
}
