package handler

import (
	"net"
	"testing"

	"micro-service-template/common/netserver"

	"github.com/panjf2000/gnet/v2"
	"github.com/prometheus/client_golang/prometheus"
)

// TestReceivedPackets 区分网络事件、完整帧、业务拒绝和下行写入。
func TestReceivedPackets(t *testing.T) {
	reg := prometheus.NewRegistry()
	previous := prometheus.DefaultRegisterer
	prometheus.DefaultRegisterer = reg
	t.Cleanup(func() { prometheus.DefaultRegisterer = previous })
	e := newPacketTestEngine()
	e.Regist(netserver.NewRecvPackMetricsHandler())
	e.Regist(NewPacketHandler())
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	check := func(want float64) {
		t.Helper()
		groups, err := reg.Gather()
		if err != nil {
			t.Fatal(err)
		}
		if len(groups) != 1 {
			t.Fatal("unexpected metrics", groups)
		}
		for _, g := range groups {
			if g.GetName() == "listener_tcp_packets_received_total" {
				if got := g.Metric[0].GetCounter().GetValue(); got != want {
					t.Fatalf("received %v, want %v", got, want)
				}
				return
			}
		}
		t.Fatal("missing packet counter")
	}
	const register = "\x00\x01\x00\x01\x00\x00A"
	const beat = "\x00\x00\x00\x02\x00\x00"
	a, b := new(stream), new(stream)
	e.OnOpen(a)
	check(0)
	defer e.OnClose(a, nil)
	a.input.WriteString(register[:2])
	traffic(e, a)
	check(0)
	a.input.WriteString(register[2:] + beat + beat)
	traffic(e, a)
	check(3)
	_, _ = a.Write([]byte("downlink"))
	check(3)
	e.OnOpen(b)
	b.input.WriteString(register + beat)
	traffic(e, b)
	if !b.closed || b.input.String() != beat {
		t.Fatal("duplicate registration must stop dispatch")
	}
	check(4)
	e.OnClose(b, nil)
	bad := new(stream)
	e.OnOpen(bad)
	bad.input.WriteString("\x00\x00\xff\x02\x00\x00")
	traffic(e, bad)
	check(4)
	e.OnClose(bad, nil)
	broken := new(failedRead)
	e.OnOpen(broken)
	broken.input.WriteString(register + beat)
	traffic(e, broken)
	if !broken.closed || broken.output.Len() != 0 {
		t.Fatal("read failure must close without a response")
	}
	check(4)
	e.OnClose(broken, nil)
	failed := new(failedAck)
	e.OnOpen(failed)
	failed.input.WriteString("\x00\x01\x00\x01\x00\x00B")
	traffic(e, failed)
	check(5)
	e.OnClose(failed, nil)
}

// failedRead 模拟帧头可读但消费整帧时连接已关闭。
type failedRead struct{ stream }

func (*failedRead) Discard(int) (int, error) { return 0, net.ErrClosed }
