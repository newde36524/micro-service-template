package netserver

import (
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

// TraceHandler 为每个上行事件创建独立的追踪跨度。
type TraceHandler struct {
	tracer trace.Tracer // 由应用配置的追踪器
}

// NewTraceHandler 复用全局追踪提供者，未配置 SDK 时无需导出。
func NewTraceHandler() *TraceHandler {
	return &TraceHandler{tracer: otel.Tracer("netserver")}
}

// OnTraffic 从事件上下文继承父链路，向下游传递当前跨度并在退出时结束。
func (h *TraceHandler) OnTraffic(ctx *ConnContext) {
	child, span := h.tracer.Start(ctx.Context, "netserver.traffic")
	defer span.End()
	ctx.Context = child
	ctx.Next()
}
