package netserver

import (
	"net"
	"testing"
	"time"

	"github.com/panjf2000/gnet/v2"
)

// pooledConn 模拟复用同一地址的不同连接。
type pooledConn struct {
	gnet.Conn
	closed bool
	state  any
	sent   string
}

func (*pooledConn) RemoteAddr() net.Addr                              { return &net.TCPAddr{Port: 1234} }
func (c *pooledConn) Close() error                                    { c.closed = true; return nil }
func (c *pooledConn) AsyncWrite(b []byte, _ gnet.AsyncCallback) error { c.sent = string(b); return nil }

func (c *pooledConn) SetContext(v any) { c.state = v }
func (c *pooledConn) Context() any     { return c.state }

// TestAddressReuse 验证旧编号无法向同地址的新连接发送或关闭它。
func TestAddressReuse(t *testing.T) {
	e := &EventEngine{customerHandler: NewRootCustomerHandler(newConnMapHandler())}
	n := &netServerImpl{eventEngine: e}
	a, b := new(pooledConn), new(pooledConn)
	e.OnOpen(a)
	first := a.state.(*ConnState).ID()
	if first == 0 || n.Send(first, []byte("A")) != nil || a.sent != "A" {
		t.Fatal("initial send")
	}
	e.OnClose(a, nil)
	e.OnOpen(b)
	second := b.state.(*ConnState).ID()
	e.OnClose(a, nil)
	if first == second || n.Send(first, []byte("old")) != ErrConnNotFound || n.Close(first) != ErrConnNotFound || b.closed || b.sent != "" {
		t.Fatal("stale ID")
	}
	if n.Send(second, []byte("B")) != nil || b.sent != "B" || n.Close(second) != nil || !b.closed {
		t.Fatal("new connection")
	}
}

// TestTimerConnectionID 检查时间轮只存编号，过期回调不会关闭重连后的连接。
func TestTimerConnectionID(t *testing.T) {
	h := newTimeoutHandler()
	e := &EventEngine{customerHandler: NewRootCustomerHandler(newConnMapHandler(), h)}
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	a, b := new(pooledConn), new(pooledConn)
	e.OnOpen(a)
	first := a.state.(*ConnState).ID()
	// 每次排空时间轮后再检查，避免把建连时的计时误当作续期。
	assertTimer := func() {
		t.Helper()
		result := make(chan bool, 1)
		if err := h.timingWheel.Drain(func(key, value any) { result <- key == first && value == nil }); err != nil {
			t.Fatal(err)
		}
		select {
		case ok := <-result:
			if !ok {
				t.Fatal("expected only connection ID and nil value")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("missing timer")
		}
	}
	assertTimer()
	e.OnTraffic(a) // 未注册业务处理器，也应独立续期。
	assertTimer()
	e.OnClose(a, nil)
	e.OnOpen(b)
	h.expire(first, nil)
	if a.closed || b.closed {
		t.Fatal("stale timer closed a connection")
	}
	h.expire(b.state.(*ConnState).ID(), nil)
	if !b.closed {
		t.Fatal("active connection not closed")
	}
	e.OnClose(b, nil)
}
