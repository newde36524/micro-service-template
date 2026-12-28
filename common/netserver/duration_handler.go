package netserver

import (
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// DurationMetricsHandler 按上行事件统计其下游的处理耗时。
type DurationMetricsHandler struct {
	duration prometheus.Histogram // 每次事件的耗时分布，单位秒
	maxNanos atomic.Int64         // 注册以来的最大耗时，单位纳秒
}

// NewDurationMetricsHandler 注册耗时分布和峰值，默认注册表中重名会 panic。
func NewDurationMetricsHandler() *DurationMetricsHandler {
	h := &DurationMetricsHandler{duration: prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "listener_tcp_traffic_duration_seconds",
		Help:    "Downstream processing time per TCP traffic event in seconds.",
		Buckets: []float64{.00001, .000025, .00005, .0001, .00025, .0005, .001, .0025, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
	})}
	peak := prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "listener_tcp_traffic_duration_max_seconds",
		Help: "Longest TCP traffic processing time since registration in seconds.",
	}, func() float64 { return time.Duration(h.maxNanos.Load()).Seconds() })
	prometheus.MustRegister(h.duration, peak)
	return h
}

// OnTraffic 记录当前事件耗时，包括提前终止和异常退出。
func (h *DurationMetricsHandler) OnTraffic(ctx *ConnContext) {
	start := time.Now()
	defer func() {
		elapsed := time.Since(start)
		h.duration.Observe(elapsed.Seconds())
		for old := h.maxNanos.Load(); int64(elapsed) > old; old = h.maxNanos.Load() {
			if h.maxNanos.CompareAndSwap(old, int64(elapsed)) {
				break
			}
		}
	}()
	ctx.Next()
}
