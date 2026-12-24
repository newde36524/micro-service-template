package svc

import (
	"testing"

	"micro-service-template/apps/listener/internal/config"

	"github.com/prometheus/client_golang/prometheus"
)

// TestSharedTCPMetrics 验证服务实例共享指标，但独立维护设备和服务状态。
func TestSharedTCPMetrics(t *testing.T) {
	a, b := NewServiceContext(config.Config{}), NewServiceContext(config.Config{})
	if a.Packets == b.Packets || a.NetServer == b.NetServer {
		t.Fatal("shared business state")
	}
	groups, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"listener_tcp_connections": true, "listener_tcp_packets_received_total": true,
		"listener_tcp_panics_total": true, "listener_tcp_close_errors_total": true,
		"listener_tcp_terminations_total": true, "listener_tcp_traffic_duration_seconds": true,
		"listener_tcp_traffic_duration_max_seconds": true,
	}
	for _, g := range groups {
		if want[g.GetName()] {
			if len(g.Metric) != 1 || len(g.Metric[0].Label) != 0 {
				t.Fatalf("unexpected labels: %v", g)
			}
			delete(want, g.GetName())
		}
	}
	if len(want) > 0 {
		t.Fatal("missing metrics", want)
	}
}
