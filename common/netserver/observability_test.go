package netserver

import (
	"io"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// isolatedMetrics 为串行测试隔离指标注册，结束时恢复进程注册表。
func isolatedMetrics(t testing.TB) *prometheus.Registry {
	reg := prometheus.NewRegistry()
	old := prometheus.DefaultRegisterer
	prometheus.DefaultRegisterer = reg
	t.Cleanup(func() { prometheus.DefaultRegisterer = old })
	return reg
}

// checkMetrics 核对每个无标签指标的值，直方图按样本数比较。
func checkMetrics(t *testing.T, reg *prometheus.Registry, want map[string]float64) {
	t.Helper()
	groups, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != len(want) {
		t.Fatalf("metrics: %v", groups)
	}
	for _, g := range groups {
		name := g.GetName()
		expected, ok := want[name]
		if !ok || len(g.Metric) != 1 || len(g.Metric[0].Label) != 0 {
			t.Fatalf("unexpected metric %v", g)
		}
		m := g.Metric[0]
		got := m.GetCounter().GetValue() + m.GetGauge().GetValue() + float64(m.GetHistogram().GetSampleCount())
		if got != expected {
			t.Errorf("%s = %v, want %v", name, got, expected)
		}
	}
}

// TestErrorHandler 验证事件分类、原始 panic 传播及外层恢复。
func TestErrorHandler(t *testing.T) {
	reg := isolatedMetrics(t)
	h := NewErrorMetricsHandler()
	ctx := NewConnContext(nil, nil, nil)
	ctx.next = func() { ctx.Terminate(); ctx.Terminate() }
	h.OnOpen(ctx)
	h.OnOpen(ctx)
	ctx.next = func() {}
	h.OnClose(ctx)
	ctx.err = io.EOF
	h.OnClose(ctx)
	ctx.terminated = false
	ctx.next = func() { ctx.Terminate(); panic(io.ErrUnexpectedEOF) }
	func() {
		defer func() {
			if recover() != io.ErrUnexpectedEOF {
				t.Fatal("panic changed")
			}
		}()
		h.OnTraffic(ctx)
	}()
	ctx.terminated = false
	ctx.next = func() { panic("traffic") }
	func() {
		defer newRecoverHandler().recover(ctx)
		h.OnTraffic(ctx)
	}()
	if !ctx.terminated {
		t.Fatal("recovery did not terminate")
	}
	checkMetrics(t, reg, map[string]float64{"listener_tcp_panics_total": 2, "listener_tcp_close_errors_total": 1, "listener_tcp_terminations_total": 1})
}

// TestDurationHandler 用虚拟时间检查分片、多帧和并发异常路径的样本与峰值。
func TestDurationHandler(t *testing.T) {
	reg := isolatedMetrics(t)
	h := NewDurationMetricsHandler()
	check := func(count, peak float64) {
		checkMetrics(t, reg, map[string]float64{"listener_tcp_traffic_duration_seconds": count, "listener_tcp_traffic_duration_max_seconds": peak})
	}
	check(0, 0)
	synctest.Test(t, func(t *testing.T) {
		conn := new(readConn)
		conn.buf.WriteString("a")
		for i, delay := range []time.Duration{8 * time.Millisecond, 2 * time.Millisecond} {
			ctx := NewConnContext(conn, nil, nil)
			ctx.next = func() {
				time.Sleep(delay)
				for {
					_, ok, err := ctx.TryRead(2, true)
					if err != nil {
						t.Fatal(err)
					}
					if !ok {
						break
					}
				}
			}
			h.OnTraffic(ctx)
			if ctx.packetCount.Load() != uint64(i*3) {
				t.Fatal("unexpected frame count")
			}
			conn.buf.WriteString("bcdef")
		}
	})
	check(2, .008)
	synctest.Test(t, func(t *testing.T) {
		var wg sync.WaitGroup
		for i := 1; i <= 32; i++ {
			wg.Go(func() {
				ctx := NewConnContext(nil, nil, nil)
				ctx.next = func() {
					time.Sleep(time.Duration(i) * time.Millisecond)
					if i == 32 {
						panic(io.EOF)
					}
					if i%2 == 0 {
						ctx.Terminate()
					}
				}
				defer func() {
					if v := recover(); (i == 32 && v != io.EOF) || (i != 32 && v != nil) {
						t.Errorf("unexpected panic %v", v)
					}
				}()
				h.OnTraffic(ctx)
			})
		}
		wg.Wait()
	})
	check(34, .032)
}

// trafficCallback 为测试提供可组合的末端业务处理器。
type trafficCallback func(*ConnContext)

// OnTraffic 执行测试提供的业务回调。
func (fn trafficCallback) OnTraffic(ctx *ConnContext) { fn(ctx) }

// TestIndependentHandlers 验证单独注册、默认追踪和换序组合的调用行为。
func TestIndependentHandlers(t *testing.T) {
	reg := isolatedMetrics(t)
	e, d, tr := NewErrorMetricsHandler(), NewDurationMetricsHandler(), NewTraceHandler()
	for _, chain := range [][]any{{e}, {d}, {tr}, {e, tr, d}, {d, e, tr}, {tr, d, e}} {
		calls := 0
		root := newRootCustomerHandler(chain...)
		root.Regist(trafficCallback(func(ctx *ConnContext) { calls++; ctx.Terminate() }))
		ctx := NewConnContext(nil, nil, nil)
		root.OnTraffic(ctx)
		if calls != 1 || !ctx.terminated {
			t.Fatal("dispatch changed")
		}
	}
	groups, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]uint64{}
	for _, g := range groups {
		m := g.Metric[0]
		counts[g.GetName()] = uint64(m.GetCounter().GetValue()) + m.GetHistogram().GetSampleCount()
	}
	if counts["listener_tcp_terminations_total"] != 4 || counts["listener_tcp_traffic_duration_seconds"] != 4 {
		t.Fatal(counts)
	}
}

// BenchmarkTrafficObservation 对比空业务回调启用观测前后的耗时和分配。
func BenchmarkTrafficObservation(b *testing.B) {
	isolatedMetrics(b)
	for _, enabled := range []bool{false, true} {
		root := newRootCustomerHandler()
		name := "baseline"
		if enabled {
			name = "observed"
			root.Regist(NewErrorMetricsHandler(), NewTraceHandler(), NewDurationMetricsHandler())
		}
		root.Regist(trafficCallback(func(*ConnContext) {}))
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				root.OnTraffic(NewConnContext(nil, nil, nil))
			}
		})
	}
}
