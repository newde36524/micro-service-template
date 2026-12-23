package netserver

import "github.com/prometheus/client_golang/prometheus"

var _ OnOpen = (*OnlineHandler)(nil)
var _ OnClose = (*OnlineHandler)(nil)

// OnlineHandler 统计连接池已接纳且尚未关闭的连接。
type OnlineHandler struct {
	online prometheus.Gauge // 当前连接数
}

// NewOnlineHandler 在默认注册表注册在线连接数，每个注册表初始化一次。
func NewOnlineHandler() *OnlineHandler {
	online := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "listener_tcp_connections",
		Help: "Current open TCP connections, including unregistered clients.",
	})
	prometheus.DefaultRegisterer.MustRegister(online)
	return &OnlineHandler{online: online}
}

// OnOpen 在连接池分配编号后计入在线数并继续管道。
func (h *OnlineHandler) OnOpen(ctx *ConnContext) {
	h.online.Inc()
	ctx.Next()
}

// OnClose 只接收连接池首次成功移除连接后的通知。
func (h *OnlineHandler) OnClose(ctx *ConnContext) {
	h.online.Dec()
	ctx.Next()
}

var _ OnTraffic = (*RecvPackHandler)(nil)

// RecvPackHandler 批量提交完整上行帧数，Prometheus 用 rate 计算 QPS。
type RecvPackHandler struct {
	received prometheus.Counter // 进程累计上行帧数
}

// NewRecvPackHandler 在默认注册表注册累计收包数，每个注册表初始化一次。
func NewRecvPackHandler() *RecvPackHandler {
	received := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "listener_tcp_packets_received_total",
		Help: "Complete inbound TCP frames decoded before business processing.",
	})
	prometheus.DefaultRegisterer.MustRegister(received)
	return &RecvPackHandler{received: received}
}

// OnTraffic 在下游完成拆帧后提交计数，半包不增加计数。
func (h *RecvPackHandler) OnTraffic(ctx *ConnContext) {
	defer func() {
		if count := ctx.packetCount.Load(); count > 0 {
			h.received.Add(float64(count))
		}
	}()
	ctx.Next()
}
