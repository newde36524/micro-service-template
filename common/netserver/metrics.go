package netserver

import "github.com/prometheus/client_golang/prometheus"

var _ OnOpen = (*OnlineMetricsHandler)(nil)
var _ OnClose = (*OnlineMetricsHandler)(nil)

// OnlineMetricsHandler 统计连接池已接纳且尚未关闭的连接。
type OnlineMetricsHandler struct {
	online prometheus.Gauge // 当前连接数
}

// NewOnlineMetricsHandler 在默认注册表注册在线连接数，每个注册表初始化一次。
func NewOnlineMetricsHandler() *OnlineMetricsHandler {
	online := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "listener_tcp_connections",
		Help: "Current open TCP connections, including unregistered clients.",
	})
	prometheus.DefaultRegisterer.MustRegister(online)
	return &OnlineMetricsHandler{online: online}
}

// OnOpen 在连接池分配编号后计入在线数并继续管道。
func (h *OnlineMetricsHandler) OnOpen(ctx *ConnContext) {
	h.online.Inc()
	ctx.Next()
}

// OnClose 只接收连接池首次成功移除连接后的通知。
func (h *OnlineMetricsHandler) OnClose(ctx *ConnContext) {
	h.online.Dec()
	ctx.Next()
}

var _ OnTraffic = (*RecvPackMetricsHandler)(nil)

// RecvPackMetricsHandler 批量提交完整上行帧数，Prometheus 用 rate 计算 QPS。
type RecvPackMetricsHandler struct {
	received prometheus.Counter // 进程累计上行帧数
}

// NewRecvPackMetricsHandler 在默认注册表注册累计收包数，每个注册表初始化一次。
func NewRecvPackMetricsHandler() *RecvPackMetricsHandler {
	received := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "listener_tcp_packets_received_total",
		Help: "Complete inbound TCP frames decoded before business processing.",
	})
	prometheus.DefaultRegisterer.MustRegister(received)
	return &RecvPackMetricsHandler{received: received}
}

// OnTraffic 在下游完成拆帧后提交计数，半包不增加计数。
func (h *RecvPackMetricsHandler) OnTraffic(ctx *ConnContext) {
	defer func() {
		if count := ctx.packetCount.Load(); count > 0 {
			h.received.Add(float64(count))
		}
	}()
	ctx.Next()
}
