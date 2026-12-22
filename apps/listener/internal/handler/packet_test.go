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

// TestBinding 验证应答失败释放占位，重复注册和旧关闭事件不覆盖当前编号。
func TestBinding(t *testing.T) {
	h := NewPacketHandler()
	e := netserver.NewEventEngine()
	e.Regist(h)
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	register := func(c gnet.Conn) {
		e.OnOpen(c)
		if c.Context() == nil {
			t.Fatal("missing state")
		}
		e.OnTraffic(c)
	}
	const frame = "\x01\x00\x01A"
	failed := new(failedAck)
	failed.input.WriteString(frame)
	register(failed)
	if !failed.closed || h.ConnectionID("A") != 0 {
		t.Fatal("failed registration published")
	}
	a, b := new(stream), new(stream)
	a.input.WriteString(frame)
	b.input.WriteString(frame)
	register(a)
	id := h.ConnectionID("A")
	if id == 0 || id != a.Context().(*netserver.ConnState).ID() {
		t.Fatal("registration")
	}
	register(b)
	e.OnClose(failed, nil)
	e.OnClose(b, nil)
	if !b.closed || b.output.Len() != 0 || h.ConnectionID("A") != id {
		t.Fatal("duplicate ID")
	}
	e.OnClose(a, nil)
	if h.ConnectionID("A") != 0 {
		t.Fatal("binding leaked")
	}
}

// checkingAck 在实际写应答的位置检查锁和占位状态。
type checkingAck struct {
	stream
	handler  *PacketHandler // 当前设备表
	reserved bool           // 已占位且写应答期间可获取写锁
}

func (c *checkingAck) Write(frame []byte) (int, error) {
	h := c.handler
	if h.mu.TryLock() {
		id, ok := h.connections["A"]
		c.reserved = ok && id == 0
		h.mu.Unlock()
	}
	return c.stream.Write(frame)
}

// TestRegistrationLock 验证应答写入期间已预留 ID，写入成功后才上线。
func TestRegistrationLock(t *testing.T) {
	h := NewPacketHandler()
	e := netserver.NewEventEngine()
	e.Regist(h)
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	c := &checkingAck{handler: h}
	e.OnOpen(c)
	defer e.OnClose(c, nil)
	c.input.WriteString("\x01\x00\x01A")
	e.OnTraffic(c)
	if !c.reserved || h.ConnectionID("A") == 0 {
		t.Fatal("registration ordering")
	}
}
