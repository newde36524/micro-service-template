package netserver

import "github.com/prometheus/client_golang/prometheus"

// ErrorMetricsHandler 分别记录经过本处理器的异常、关闭错误和主动终止。
type ErrorMetricsHandler struct {
	panics       prometheus.Counter // 下游抛出的异常次数
	closeErrors  prometheus.Counter // 携带错误的关闭通知数
	terminations prometheus.Counter // 正常返回时新增的终止请求数
}

// NewErrorMetricsHandler 向默认注册表注册三项计数器，重复注册会 panic。
func NewErrorMetricsHandler() *ErrorMetricsHandler {
	h := &ErrorMetricsHandler{
		panics:       prometheus.NewCounter(prometheus.CounterOpts{Name: "listener_tcp_panics_total", Help: "Panics propagated by downstream TCP handlers."}),
		closeErrors:  prometheus.NewCounter(prometheus.CounterOpts{Name: "listener_tcp_close_errors_total", Help: "TCP close notifications with a non-nil error."}),
		terminations: prometheus.NewCounter(prometheus.CounterOpts{Name: "listener_tcp_terminations_total", Help: "Open or traffic events returning normally with a new termination request."}),
	}
	prometheus.MustRegister(h.panics, h.closeErrors, h.terminations)
	return h
}

// countPanic 在退出时计数并重抛原值，保留调用方的恢复策略。
func (h *ErrorMetricsHandler) countPanic() {
	if v := recover(); v != nil {
		h.panics.Inc()
		panic(v)
	}
}

// observe 只统计下游正常返回时从未终止转为终止的事件。
func (h *ErrorMetricsHandler) observe(ctx *ConnContext) {
	defer h.countPanic()
	terminated := ctx.terminated
	ctx.Next()
	if !terminated && ctx.terminated {
		h.terminations.Inc()
	}
}

// OnOpen 观察建连事件中的异常和主动终止。
func (h *ErrorMetricsHandler) OnOpen(ctx *ConnContext) { h.observe(ctx) }

// OnTraffic 观察一次流量事件中的异常和主动终止。
func (h *ErrorMetricsHandler) OnTraffic(ctx *ConnContext) { h.observe(ctx) }

// OnClose 按引擎传入的关闭错误计数，并继续观察下游异常。
func (h *ErrorMetricsHandler) OnClose(ctx *ConnContext) {
	defer h.countPanic()
	if ctx.Err() != nil {
		h.closeErrors.Inc()
	}
	ctx.Next()
}
