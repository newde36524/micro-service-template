package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"testing"

	"micro-service-template/apps/listener/internal/protocol"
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
func (c *stream) Discard(n int) (int, error)  { return len(c.input.Next(n)), nil }
func (c *stream) Context() any                { return c.state }
func (c *stream) SetContext(v any)            { c.state = v }
func (c *stream) Close() error                { c.closed = true; return nil }
func (c *stream) Write(b []byte) (int, error) { return c.output.Write(b) }

// TestPacketHandler 验证头部与正文分片、连续心跳及非法上行。
func TestPacketHandler(t *testing.T) {
	e := newPacketTestEngine()
	e.Regist(NewPacketHandler())
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	const register = "\x00\x02\x00\x01\x00\x00A1"
	const beat = "\x00\x00\x00\x02\x00\x00"
	for i := 1; i < len(register); i++ {
		c := new(stream)
		e.OnOpen(c)
		c.input.WriteString(register[:i])
		traffic(e, c)
		if c.closed || c.output.Len() != 0 || c.input.Len() != i {
			t.Fatal("partial frame")
		}
		c.input.WriteString(register[i:] + beat)
		traffic(e, c)
		if c.output.String() != "\x00\x02\x00\x01\x00\x01A1\x00\x00\x00\x02\x00\x01" {
			t.Fatal("ack")
		}
		c.input.WriteString(register)
		traffic(e, c)
		if !c.closed {
			t.Fatal("repeat registration")
		}
		e.OnClose(c, nil)
	}
	for _, bad := range []string{beat, "\x00\x01\x00\x01\x00\x01", "\x00\x01\x00\x01\x01\x00", "\x00\x01\x00\x01\x00\x00!", "\x00\x41\x00\x01\x00\x00", "\x00\x01\x00\x03\x00\x00", "\x00\x00\xff\x02\x00\x00"} {
		c := new(stream)
		e.OnOpen(c)
		c.input.WriteString(bad)
		traffic(e, c)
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
	e := newPacketTestEngine()
	e.Regist(h)
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	register := func(c gnet.Conn) {
		e.OnOpen(c)
		if c.Context() == nil {
			t.Fatal("missing state")
		}
		traffic(e, c)
	}
	const frame = "\x00\x01\x00\x01\x00\x00A"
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
	e := newPacketTestEngine()
	e.Regist(h)
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	c := &checkingAck{handler: h}
	e.OnOpen(c)
	defer e.OnClose(c, nil)
	c.input.WriteString("\x00\x01\x00\x01\x00\x00A")
	traffic(e, c)
	if !c.reserved || h.ConnectionID("A") == 0 {
		t.Fatal("registration ordering")
	}
}

// failedPeek 模拟预读帧头失败。
type failedPeek struct{ stream }

func (*failedPeek) Peek(int) ([]byte, error) { return nil, net.ErrClosed }

// shortAck 模拟应答只写出部分字节。
type shortAck struct{ stream }

func (*shortAck) Write(b []byte) (int, error) { return len(b) - 1, nil }

// TestTrafficErrors 验证预读失败、短写及中途遇到非法帧时的处理顺序。
func TestTrafficErrors(t *testing.T) {
	e := newPacketTestEngine()
	h := NewPacketHandler()
	e.Regist(h)
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	const register = "\x00\x01\x00\x01\x00\x00A"
	const beat = "\x00\x00\x00\x02\x00\x00"
	broken := new(failedPeek)
	e.OnOpen(broken)
	broken.input.WriteString(register)
	traffic(e, broken)
	if !broken.closed || broken.input.String() != register {
		t.Fatal("peek error ignored")
	}
	e.OnClose(broken, nil)
	short := new(shortAck)
	e.OnOpen(short)
	short.input.WriteString(register + beat)
	traffic(e, short)
	if !short.closed || short.input.String() != beat || h.ConnectionID("A") != 0 {
		t.Fatal("short write published registration or consumed heartbeat")
	}
	e.OnClose(short, nil)
	c := new(stream)
	e.OnOpen(c)
	defer e.OnClose(c, nil)
	c.input.WriteString(register + beat + "\x00\x00\xff\x02\x00\x00" + beat)
	traffic(e, c)
	if !c.closed || c.output.String() != "\x00\x01\x00\x01\x00\x01A\x00\x00\x00\x02\x00\x01" {
		t.Fatalf("closed=%v, responses=%x", c.closed, c.output.Bytes())
	}
}

// traffic 模拟事件循环应用关闭动作。
func traffic(e *netserver.EventEngine, c gnet.Conn) {
	if e.OnTraffic(c) == gnet.Close {
		_ = c.Close()
	}
}

// panicAck 模拟注册应答时的异常退出。
type panicAck struct{ stream }

func (*panicAck) Write([]byte) (int, error) { panic("ack") }

// TestRegistrationRecovery 验证异常回滚、最大半包、批量心跳和迟到关闭。
func TestRegistrationRecovery(t *testing.T) {
	h := NewPacketHandler()
	e := newPacketTestEngine()
	e.Regist(h)
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	frame := append([]byte{0, 64, 0, 1, 0, 0}, bytes.Repeat([]byte("a"), 64)...)
	id := string(frame[6:])
	broken := new(panicAck)
	e.OnOpen(broken)
	broken.input.Write(frame)
	traffic(e, broken)
	if !broken.closed || len(h.connections) != 0 {
		t.Fatal("panic left reservation")
	}
	c := new(stream)
	e.OnOpen(c)
	defer e.OnClose(c, nil)
	c.input.Write(frame[:69])
	traffic(e, c)
	if c.closed || c.input.Len() != 69 {
		t.Fatal("lost partial register")
	}
	c.input.Write(frame[69:])
	c.input.Write(bytes.Repeat([]byte{0, 0, 0, 2, 0, 0}, 100))
	traffic(e, c)
	e.OnClose(broken, nil)
	if c.closed || c.output.Len() != 670 || h.ConnectionID(id) == 0 {
		t.Fatal("reconnect failed")
	}
}

// TestTwoRegistrations 验证同批第二次注册不会覆盖首个绑定或消费后续数据。
func TestTwoRegistrations(t *testing.T) {
	e := newPacketTestEngine()
	h := NewPacketHandler()
	e.Regist(h)
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	c := new(stream)
	e.OnOpen(c)
	const reg = "\x00\x01\x00\x01\x00\x00"
	c.input.WriteString(reg + "A" + reg + "B")
	traffic(e, c)
	if !c.closed || c.output.Len() != 7 || c.input.Len() != 7 || h.ConnectionID("A") == 0 || h.ConnectionID("B") != 0 {
		t.Fatal("second registration was accepted")
	}
	e.OnClose(c, nil)
	if len(h.connections) != 0 {
		t.Fatal("stale binding")
	}
}

// newPacketTestEngine 创建使用内存推送函数的协议测试引擎。
func newPacketTestEngine() *netserver.EventEngine {
	e := netserver.NewEventEngine()
	netserver.NewBaseContext(e, nil).SetQueuePusher(func(context.Context, string, string) error { return nil })
	return e
}

// TestUplinkQueue 验证分片注册只推送一次，合包和独立心跳均正常应答且不依赖队列。
func TestUplinkQueue(t *testing.T) {
	const register = "\x00\x01\x00\x01\x00\x00A"
	const heartbeat = "\x00\x00\x00\x02\x00\x00"
	const registerAck = "\x00\x01\x00\x01\x00\x01A"
	const heartbeatAck = "\x00\x00\x00\x02\x00\x01"
	for _, pushErr := range []error{nil, net.ErrClosed} {
		e := netserver.NewEventEngine()
		h := NewPacketHandler()
		e.Regist(h)
		calls := 0
		ctx := netserver.NewBaseContext(e, nil)
		ctx.SetQueuePusher(func(_ context.Context, key, val string) error {
			calls++
			var packet protocol.Packet
			if json.Unmarshal([]byte(val), &packet) != nil || key != "A" || string(protocol.Encode(packet)) != register {
				t.Errorf("unexpected uplink %q %q", key, val)
			}
			return pushErr
		})
		e.OnBoot(gnet.Engine{})
		c := new(stream)
		e.OnOpen(c)
		c.input.WriteString(register[:4])
		traffic(e, c)
		if calls != 0 || c.closed || c.output.Len() != 0 {
			t.Fatal("partial frame")
		}
		c.input.WriteString(register[4:] + heartbeat + heartbeat)
		traffic(e, c)
		want := registerAck
		if pushErr == nil {
			want += heartbeatAck + heartbeatAck
		}
		if calls != 1 || c.closed != (pushErr != nil) || c.output.String() != want {
			t.Fatalf("pushErr=%v calls=%d closed=%v output=%x", pushErr, calls, c.closed, c.output.Bytes())
		}
		if pushErr == nil {
			ctx.SetQueuePusher(nil)
			c.input.WriteString(heartbeat)
			traffic(e, c)
			if c.closed || c.output.String() != want+heartbeatAck || h.ConnectionID("A") == 0 {
				t.Fatal("heartbeat requires queue or lost binding")
			}
			c.input.WriteString(register)
			traffic(e, c)
			if !c.closed || calls != 1 {
				t.Fatal("duplicate registration")
			}
		}
		e.OnClose(c, nil)
		e.OnShutdown(gnet.Engine{})
		if h.ConnectionID("A") != 0 {
			t.Fatal("stale binding")
		}
	}
}
