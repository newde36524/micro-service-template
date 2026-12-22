package netserver

import (
	"net"
	"testing"

	"github.com/panjf2000/gnet/v2"
)

// pooledConn 模拟复用同一地址的不同连接。
type pooledConn struct {
	gnet.Conn
	closed bool
	sent   string
}

func (*pooledConn) RemoteAddr() net.Addr                              { return &net.TCPAddr{Port: 1234} }
func (c *pooledConn) Close() error                                    { c.closed = true; return nil }
func (c *pooledConn) AsyncWrite(b []byte, _ gnet.AsyncCallback) error { c.sent = string(b); return nil }

// closeGate 在业务解绑完成前阻塞关闭事件。
type closeGate struct{ started, release chan struct{} }

func (g *closeGate) OnClose(ctx *ConnContext) { close(g.started); <-g.release; ctx.Next() }

// TestAddressReuse 验证解绑期间拒绝地址覆盖，旧关闭事件不影响新连接。
func TestAddressReuse(t *testing.T) {
	gate := &closeGate{make(chan struct{}), make(chan struct{})}
	e := &EventEngine{customerHandler: NewRootCustomerHandler(newConnMapHandler(), gate)}
	n := &netServerImpl{eventEngine: e}
	a, b, c := new(pooledConn), new(pooledConn), new(pooledConn)
	addr := a.RemoteAddr().String()
	e.OnOpen(a)
	done := make(chan struct{})
	go func() { e.OnClose(a, nil); close(done) }()
	<-gate.started
	e.OnOpen(b)
	e.OnClose(b, nil)
	if !b.closed || n.Send(addr, []byte("A")) != nil || a.sent != "A" || b.sent != "" {
		t.Fatal("address overwritten")
	}
	close(gate.release)
	<-done
	if n.Send(addr, nil) != ErrConnNotFound {
		t.Fatal("stale address")
	}
	e.OnOpen(c)
	e.OnClose(a, nil)
	if n.Send(addr, []byte("C")) != nil || c.sent != "C" {
		t.Fatal("new connection lost")
	}
}
