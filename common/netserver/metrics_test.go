package netserver

import (
	"sync"
	"testing"

	"github.com/panjf2000/gnet/v2"
	"github.com/prometheus/client_golang/prometheus"
)

// TestOnlineMetrics 覆盖初始零值、并发建连、超时关闭及重复关闭通知。
func TestOnlineMetrics(t *testing.T) {
	reg := prometheus.NewRegistry()
	previous := prometheus.DefaultRegisterer
	prometheus.DefaultRegisterer = reg
	t.Cleanup(func() { prometheus.DefaultRegisterer = previous })
	e := NewEventEngine()
	e.Regist(NewOnlineMetricsHandler())
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	check := func(want float64) {
		t.Helper()
		groups, err := reg.Gather()
		if err != nil {
			t.Fatal(err)
		}
		if len(groups) != 1 || groups[0].GetName() != "listener_tcp_connections" {
			t.Fatalf("metrics: %v", groups)
		}
		for _, g := range groups {
			if len(g.Metric) != 1 || len(g.Metric[0].Label) != 0 {
				t.Fatal("unexpected labels")
			}
		}
		if got := groups[0].Metric[0].GetGauge().GetValue(); got != want {
			t.Fatalf("online %v, want %v", got, want)
		}
	}
	check(0)
	conns := make([]pooledConn, 32)
	var wg sync.WaitGroup
	for i := range conns {
		wg.Go(func() { e.OnOpen(&conns[i]) })
	}
	wg.Wait()
	check(32)
	c := &conns[0]
	h := &TimeoutHandler{eventEngine: e}
	h.expire(c.state.(*ConnState).ID(), idleTimer{current: c.state.(*ConnState).version, version: 1})
	if !c.closed {
		t.Fatal("timeout did not request close")
	}
	e.OnClose(c, nil)
	e.OnClose(c, nil)
	check(31)
	for i := 1; i < len(conns); i++ {
		wg.Go(func() { e.OnClose(&conns[i], nil) })
	}
	wg.Wait()
	check(0)
}

// TestConcurrentReceive 验证不同连接同时拆帧时共享指标累计准确。
func TestConcurrentReceive(t *testing.T) {
	const workers, frames = 8, 1000
	reg := prometheus.NewRegistry()
	previous := prometheus.DefaultRegisterer
	prometheus.DefaultRegisterer = reg
	t.Cleanup(func() { prometheus.DefaultRegisterer = previous })
	h := NewRecvPackMetricsHandler()
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			c := new(readConn)
			c.buf.Write(make([]byte, frames))
			ctx := NewConnContext(c, nil, nil)
			ctx.next = func() {
				for range frames {
					if _, ok, err := ctx.TryRead(1, true); !ok || err != nil {
						t.Errorf("read failed: %v", err)
						return
					}
				}
			}
			h.OnTraffic(ctx)
		})
	}
	wg.Wait()
	groups, err := reg.Gather()
	if err != nil || len(groups) != 1 {
		t.Fatalf("metrics: %v, %v", groups, err)
	}
	if got := groups[0].Metric[0].GetCounter().GetValue(); got != workers*frames {
		t.Fatalf("got %v packets, want %d", got, workers*frames)
	}
}
