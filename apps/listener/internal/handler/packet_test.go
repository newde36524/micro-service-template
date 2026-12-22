package handler

import (
	"bytes"
	"net"
	"testing"

	"micro-service-template/common/netserver"

	"github.com/panjf2000/gnet/v2"
)

// stream 模拟事件循环中的输入缓冲、应答及连接状态。
type stream struct {
	gnet.Conn
	input, output bytes.Buffer
	state         any
	closed        bool
}

func (c *stream) RemoteAddr() net.Addr        { return &net.TCPAddr{} }
func (c *stream) InboundBuffered() int        { return c.input.Len() }
func (c *stream) Peek(n int) ([]byte, error)  { return c.input.Bytes()[:n], nil }
func (c *stream) Next(n int) ([]byte, error)  { return c.input.Next(n), nil }
func (c *stream) Context() any                { return c.state }
func (c *stream) SetContext(v any)            { c.state = v }
func (c *stream) Close() error                { c.closed = true; return nil }
func (c *stream) Write(b []byte) (int, error) { return c.output.Write(b) }

// TestPacketHandler 验证头部与正文分片、连续心跳及非法上行。
func TestPacketHandler(t *testing.T) {
	e := netserver.NewEventEngine()
	e.Regist(NewPacketHandler())
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	const register = "\x01\x00\x02A1"
	const beat = "\x02\x00\x00"
	for i := 1; i < len(register); i++ {
		c := new(stream)
		e.OnOpen(c)
		c.input.WriteString(register[:i])
		e.OnTraffic(c)
		if c.closed || c.output.Len() != 0 || c.input.Len() != i {
			t.Fatal("partial frame")
		}
		c.input.WriteString(register[i:] + beat)
		e.OnTraffic(c)
		if c.output.String() != register+beat {
			t.Fatal("ack")
		}
		c.input.WriteString(register)
		e.OnTraffic(c)
		if !c.closed {
			t.Fatal("repeat registration")
		}
		e.OnClose(c, nil)
	}
	for _, bad := range []string{beat, "\x01\x00\x01!", "\x01\x00\x41", "\x03\x00\x01", "\xff\x00\x00"} {
		c := new(stream)
		e.OnOpen(c)
		c.input.WriteString(bad)
		e.OnTraffic(c)
		if !c.closed {
			t.Fatalf("accepted %x", bad)
		}
		e.OnClose(c, nil)
	}
}

// failedAck 模拟注册应答写入失败。
type failedAck struct{ stream }

func (*failedAck) Write([]byte) (int, error) { return 0, net.ErrClosed }

// TestBinding 检查注册应答失败和重复注册不会覆盖已有绑定。
func TestBinding(t *testing.T) {
	h := NewPacketHandler()
	frame := []byte("\x01\x00\x01A")
	if h.accept(&failedAck{}, 1, frame) == nil {
		t.Fatal("missing write error")
	}
	a, b := new(stream), new(stream)
	if h.accept(a, 1, frame) != nil || h.accept(b, 1, frame) == nil || b.output.Len() != 0 {
		t.Fatal("registration")
	}
	if err := h.WithAddress("A", func(addr string) error {
		if addr != a.RemoteAddr().String() {
			t.Fatal(addr)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
