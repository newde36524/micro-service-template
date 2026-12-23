package netserver

import (
	"bytes"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/panjf2000/gnet/v2"
	"github.com/zeromicro/go-zero/core/logx"
)

// pooledConn 模拟复用同一地址的不同连接。
type pooledConn struct {
	gnet.Conn
	closed bool
	state  any
	sent   string
}

func (*pooledConn) RemoteAddr() net.Addr { return &net.TCPAddr{Port: 1234} }
func (c *pooledConn) Close() error       { c.closed = true; return nil }

func (c *pooledConn) SetContext(v any) { c.state = v }
func (c *pooledConn) Context() any     { return c.state }

// TestAddressReuse 验证旧编号无法向同地址的新连接发送或关闭它。
func TestAddressReuse(t *testing.T) {
	e := &EventEngine{customerHandler: newRootCustomerHandler(newConnMapHandler())}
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

// TestTimerConnectionID 检查时间轮存储编号和版本，过期回调不会关闭重连后的连接。
func TestTimerConnectionID(t *testing.T) {
	h := newTimeoutHandler()
	e := &EventEngine{customerHandler: newRootCustomerHandler(newConnMapHandler(), h)}
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	a, b := new(pooledConn), new(pooledConn)
	e.OnOpen(a)
	first := a.state.(*ConnState).ID()
	if conn, ok := e.connMap.Load(first); !ok || conn != a {
		t.Fatal("connection map must store the original connection")
	}
	current := a.state.(*ConnState).version
	// 每次排空时间轮后再检查，避免把建连时的计时误当作续期。
	assertTimer := func(version int64) {
		t.Helper()
		result := make(chan bool, 1)
		if err := h.timingWheel.Drain(func(key, value any) {
			result <- key == first && value == (idleTimer{current: current, version: version, remoteAddr: ":1234"})
		}); err != nil {
			t.Fatal(err)
		}
		select {
		case ok := <-result:
			if !ok {
				t.Fatal("expected only connection ID and timer version")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("missing timer")
		}
	}
	assertTimer(1)
	e.OnTraffic(a) // 未注册业务处理器，也应独立续期。
	assertTimer(2)
	h.expire(first, idleTimer{current: current, version: 1})
	if a.closed {
		t.Fatal("renewed connection closed")
	}
	e.OnClose(a, nil)
	e.OnOpen(b)
	h.expire(first, idleTimer{current: current, version: 2})
	if a.closed || b.closed {
		t.Fatal("stale timer closed a connection")
	}
	h.expire(b.state.(*ConnState).ID(), idleTimer{current: b.state.(*ConnState).version, version: 1})
	if !b.closed || e.OnTraffic(b) != gnet.Close {
		t.Fatal("active connection not closed")
	}
	e.OnClose(b, nil)
}

// AsyncWrite 记录测试连接收到的单次异步提交。
func (c *pooledConn) AsyncWrite(b []byte, _ gnet.AsyncCallback) error { c.sent = string(b); return nil }

// TestCloseReclaimsState 验证关闭后无活动计时或连接索引。
func TestCloseReclaimsState(t *testing.T) {
	h := newTimeoutHandler()
	e := &EventEngine{customerHandler: newRootCustomerHandler(newConnMapHandler(), h)}
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	for range 100 {
		c := new(pooledConn)
		e.OnOpen(c)
		if e.OnTraffic(c) != gnet.None {
			t.Fatal("unexpected close")
		}
		e.OnClose(c, nil)
	}
	e.connMap.Range(func(key, value any) bool { t.Errorf("残留连接 %v", key); return false })
	// 第二次 Drain 被接收前，时间轮已等待上一次所有回调结束。
	remaining := make(chan struct{}, 1)
	if err := h.timingWheel.Drain(func(key, value any) {
		select {
		case remaining <- struct{}{}:
		default:
		}
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.timingWheel.Drain(func(key, value any) {}); err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 0 {
		t.Fatal("残留计时任务")
	}
}

// recordingConn 记录并发提交的完整帧，模拟尚未执行的异步写入。
type recordingConn struct {
	pooledConn
	mu     sync.Mutex // 保护并发记录
	frames [][]byte   // 按提交顺序持有帧
	err    error      // 提交时立即返回的错误
}

// AsyncWrite 只记录提交，测试无需等待回调。
func (c *recordingConn) AsyncWrite(b []byte, _ gnet.AsyncCallback) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.frames = append(c.frames, b)
	return c.err
}

// TestSingleSubmission 验证连续与并发下发超过 64 KiB 后仍逐帧提交，失败不重试。
func TestSingleSubmission(t *testing.T) {
	e := &EventEngine{customerHandler: newRootCustomerHandler(newConnMapHandler())}
	server := &netServerImpl{eventEngine: e}
	c := new(recordingConn)
	e.OnOpen(c)
	defer e.OnClose(c, nil)
	id := c.state.(*ConnState).ID()
	send := func(i int) {
		frame := make([]byte, 4102)
		frame[0], frame[3], frame[5], frame[6] = 16, 3, 1, byte(i)
		if err := server.Send(id, frame); err != nil {
			t.Error(err)
		}
	}
	for i := range 20 {
		send(i)
	}
	var wg sync.WaitGroup
	for i := 20; i < 40; i++ {
		wg.Go(func() { send(i) })
	}
	wg.Wait()
	seen := map[byte]bool{}
	for _, frame := range c.frames {
		if len(frame) != 4102 || frame[6] >= 40 || seen[frame[6]] {
			t.Fatal("unexpected submission")
		}
		seen[frame[6]] = true
	}
	if len(seen) != 40 || c.closed {
		t.Fatal("lost submission")
	}
	c.err = io.ErrClosedPipe
	if err := server.Send(id, []byte("fail")); err != io.ErrClosedPipe || len(c.frames) != 41 {
		t.Fatal("submission error retried or lost")
	}
}

// brokenOpen 模拟业务建连初始化异常。
type brokenOpen struct{}

// OnOpen 在连接已加入索引后触发异常。
func (brokenOpen) OnOpen(*ConnContext) { panic("open") }

// TestOpenFailure 验证异常建连触发关闭并清理连接索引。
func TestOpenFailure(t *testing.T) {
	e := NewEventEngine()
	e.Regist(brokenOpen{})
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	c := new(pooledConn)
	if _, action := e.OnOpen(c); action != gnet.Close {
		t.Fatal("open failure ignored")
	}
	e.OnClose(c, nil)
	if _, ok := e.connMap.Load(c.state.(*ConnState).ID()); ok {
		t.Fatal("stale connection")
	}
}

// TestEarlyStop 验证启动前收到停止请求时不再进入事件循环。
func TestEarlyStop(t *testing.T) {
	n := New(NetConfig{}).(*netServerImpl)
	if n.Stop() != nil || n.eventEngine.OnBoot(gnet.Engine{}) != gnet.Shutdown {
		t.Fatal("early stop ignored")
	}
}

// failedCloseConn 模拟关闭提交失败且远端地址已释放的连接。
type failedCloseConn struct {
	pooledConn
	addr *net.TCPAddr // 仅在建连期间可访问的地址
}

// Close 记录关闭尝试并返回连接已关闭错误。
func (c *failedCloseConn) Close() error { c.closed = true; return net.ErrClosed }

// RemoteAddr 禁止时间轮协程访问事件循环持有的地址。
func (c *failedCloseConn) RemoteAddr() net.Addr {
	if c.state != nil {
		panic("unexpected RemoteAddr call after open")
	}
	return c.addr
}

// TestExpireCloseError 验证超时关闭失败时无需读取远端地址。
func TestExpireCloseError(t *testing.T) {
	h := newTimeoutHandler()
	e := &EventEngine{customerHandler: newRootCustomerHandler(newConnMapHandler(), h)}
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	c := &failedCloseConn{addr: &net.TCPAddr{IP: net.IPv6loopback, Port: 1234}}
	e.OnOpen(c)
	defer e.OnClose(c, nil)
	c.addr.Port = 5678
	const want = "[::1]:1234"
	if NewConnContext(c, e, nil).RemoteAddr() != want || e.OnTraffic(c) != gnet.None {
		t.Fatal("lost address on renewal")
	}
	timers := make(chan idleTimer, 1)
	if err := h.timingWheel.Drain(func(_, value any) { timers <- value.(idleTimer) }); err != nil {
		t.Fatal(err)
	}
	select {
	case timer := <-timers:
		if timer.remoteAddr != want || timer.version != 2 {
			t.Fatalf("unexpected timer: %+v", timer)
		}
		h.expire(c.state.(*ConnState).ID(), timer)
	case <-time.After(2 * time.Second):
		t.Fatal("missing timer")
	}
	if !c.closed {
		t.Fatal("missing close attempt")
	}
}

// TestIdleCloseLog 验证普通断开不记超时，超时仅在收到首次关闭通知时记录地址。
func TestIdleCloseLog(t *testing.T) {
	var output bytes.Buffer
	previous := logx.Reset()
	defer logx.SetWriter(previous)
	logx.SetWriter(logx.NewWriter(&output))
	h := newTimeoutHandler()
	e := &EventEngine{customerHandler: newRootCustomerHandler(newConnMapHandler(), h)}
	e.OnBoot(gnet.Engine{})
	defer e.OnShutdown(gnet.Engine{})
	normal := new(pooledConn)
	e.OnOpen(normal)
	e.OnClose(normal, nil)
	c := new(pooledConn)
	e.OnOpen(c)
	state := c.state.(*ConnState)
	h.expire(state.ID(), idleTimer{current: state.version, version: 1, remoteAddr: state.remoteAddr})
	if output.Len() != 0 {
		t.Fatalf("premature timeout log: %s", output.String())
	}
	e.OnClose(c, nil)
	e.OnClose(c, nil)
	t.Log(output.String())
	if bytes.Count(output.Bytes(), []byte("空闲超时")) != 1 || !bytes.Contains(output.Bytes(), []byte("id=2 remote=:1234")) {
		t.Fatal("expected one timeout log with peer address")
	}
}
