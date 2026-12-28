package handler

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"micro-service-template/apps/iot/internal/svc"
	"micro-service-template/apps/sys/client/sys"

	"google.golang.org/grpc"
)

// printStub 在内存中替代生成客户端的打印方法。
type printStub struct {
	sys.Sys
	call func(context.Context, *sys.PrintIotMessageRequest) error // 逐次检查请求并返回模拟错误
}

// PrintIotMessage 转交当前上下文和消息，返回空响应与模拟结果。
func (s printStub) PrintIotMessage(ctx context.Context, in *sys.PrintIotMessageRequest, _ ...grpc.CallOption) (*sys.PrintIotMessageResponse, error) {
	return &sys.PrintIotMessageResponse{}, s.call(ctx, in)
}

// TestForwardRetry 在虚拟时间下验证上下文、历史空键、原始字节及重试间隔。
func TestForwardRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		type marker struct{}
		ctx := context.WithValue(t.Context(), marker{}, "trace")
		start := time.Now()
		calls := 0
		client := printStub{call: func(c context.Context, in *sys.PrintIotMessageRequest) error {
			calls++
			if c.Value(marker{}) != "trace" || in.Key != "" || string(in.Value) != "a\x00\xff" {
				t.Fatal("message changed")
			}
			if calls == 1 {
				return errors.New("unavailable")
			}
			return nil
		}}
		h := NewUplinkHandler(t.Context(), &svc.ServiceContext{Sys: client})
		if err := h.Consume(ctx, "", "a\x00\xff"); err != nil || calls != 2 || time.Since(start) != time.Second {
			t.Fatalf("calls=%d err=%v", calls, err)
		}
	})
}

// TestShutdown 验证停机中断当前重试且不会继续转发后续消息。
func TestShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lifetime, cancel := context.WithCancel(t.Context())
		defer cancel()
		calls := 0
		client := printStub{call: func(context.Context, *sys.PrintIotMessageRequest) error {
			calls++
			return errors.New("offline")
		}}
		h := NewUplinkHandler(lifetime, &svc.ServiceContext{Sys: client})
		result := make(chan error, 1)
		go func() { result <- h.Consume(t.Context(), "A", "data") }()
		synctest.Wait()
		cancel()
		if !errors.Is(<-result, context.Canceled) || !errors.Is(h.Consume(t.Context(), "A", "next"), context.Canceled) || calls != 1 {
			t.Fatalf("calls=%d", calls)
		}
	})
}
