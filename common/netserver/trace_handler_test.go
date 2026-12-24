package netserver

import (
	"context"
	"io"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

// TestTraceHandler 验证事件跨度的父子关系、隔离和退出时机。
func TestTraceHandler(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	h := &TraceHandler{tracer: provider.Tracer("test")}
	parentCtx, parent := h.tracer.Start(context.Background(), "parent")
	defer parent.End()
	type key int
	for i := range 3 {
		ctx := NewConnContext(nil, nil, nil)
		ctx.Context = context.WithValue(parentCtx, key(0), "in")
		ctx.next = func() {
			if ctx.Value(key(0)) != "in" || !trace.SpanFromContext(ctx).IsRecording() {
				t.Fatal("missing context or span")
			}
			ctx.WithValue(key(1), "out")
			switch i {
			case 1:
				ctx.Terminate()
			case 2:
				panic(io.EOF)
			}
		}
		func() {
			defer func() {
				if v := recover(); v != nil && v != io.EOF {
					panic(v)
				} else if (i == 2) != (v != nil) {
					t.Fatal("panic changed")
				}
			}()
			h.OnTraffic(ctx)
		}()
		spans := recorder.Ended()
		if len(spans) != i+1 || ctx.Value(key(1)) != "out" || ctx.terminated != (i == 1) {
			t.Fatal("event exit changed")
		}
		s := spans[i]
		if s.Name() != "netserver.traffic" || s.Parent().SpanID() != parent.SpanContext().SpanID() || s.SpanContext().TraceID() != parent.SpanContext().TraceID() || s.SpanContext().SpanID() != trace.SpanContextFromContext(ctx).SpanID() {
			t.Fatal("unexpected ancestry")
		}
		if i > 0 && s.SpanContext().SpanID() == spans[i-1].SpanContext().SpanID() {
			t.Fatal("reused event span")
		}
	}
}

// TestTraceWithoutSampling 确认不采样时业务仍执行一次。
func TestTraceWithoutSampling(t *testing.T) {
	provider := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.NeverSample()))
	h := &TraceHandler{tracer: provider.Tracer("test")}
	ctx := NewConnContext(nil, nil, nil)
	calls := 0
	ctx.next = func() {
		calls++
		if trace.SpanFromContext(ctx).IsRecording() {
			t.Fatal("unexpected recording")
		}
	}
	h.OnTraffic(ctx)
	if calls != 1 {
		t.Fatal(calls)
	}
}
