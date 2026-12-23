package netserver

import (
	"bytes"
	"io"
	"net"
	"testing"

	"github.com/panjf2000/gnet/v2"
)

// readConn 复用同一片临时存储，模拟后续读取覆盖前一帧。
type readConn struct {
	gnet.Conn
	buf   bytes.Buffer // 尚未消费的字节
	short bool         // 模拟短消费
	err   error        // 模拟底层读取错误
}

func (c *readConn) InboundBuffered() int { return c.buf.Len() }
func (c *readConn) Peek(n int) ([]byte, error) {
	if c.err != nil {
		return nil, c.err
	}
	return c.buf.Bytes()[:n], nil
}

// Discard 立即覆盖已消费数据，模拟底层归还内存池。
func (c *readConn) Discard(n int) (int, error) {
	if c.short {
		n--
	}
	clear(c.buf.Next(n))
	return n, nil
}

// TestShortDiscard 短消费不得交付或计数。
func TestShortDiscard(t *testing.T) {
	c := &readConn{short: true}
	c.buf.WriteString("ab")
	ctx := NewConnContext(c, nil, nil)
	if b, ok, err := ctx.TryRead(2, true); b != nil || ok || err != io.ErrUnexpectedEOF || ctx.packetCount.Load() != 0 {
		t.Fatal("short discard")
	}
}

// TestTryRead 验证预读、半包、消费和错误传递。
func TestTryRead(t *testing.T) {
	c := new(readConn)
	ctx := NewConnContext(c, nil, nil)
	c.buf.WriteString("ab")
	for _, consume := range []bool{false, true} {
		if data, ok, err := NewConnContext(nil, nil, nil).TryRead(1, consume); data != nil || ok || err != nil {
			t.Fatal("read without connection")
		}
		for _, n := range []int{-1, 0, 3} {
			if data, ok, err := ctx.TryRead(n, consume); ok || data != nil || err != nil || c.buf.String() != "ab" {
				t.Fatalf("unexpected read for n=%d", n)
			}
		}
		c.err = net.ErrClosed
		if data, ok, err := ctx.TryRead(1, consume); ok || data != nil || err != net.ErrClosed {
			t.Fatal("missing read error")
		}
		c.err = nil
	}
	for range 2 {
		if data, ok, err := ctx.TryRead(2, false); !ok || string(data) != "ab" || err != nil {
			t.Fatal("peek failed")
		}
	}
	if ctx.packetCount.Load() != 0 || c.buf.Len() != 2 {
		t.Fatal("unexpected consumption")
	}
	c.buf.WriteString("c")
	if data, ok, err := ctx.TryRead(3, true); !ok || string(data) != "abc" || err != nil || ctx.packetCount.Load() != 1 || c.buf.Len() != 0 {
		t.Fatal("frame read failed")
	}
}

// TestReadAll 验证连续帧的独立存储、末尾半包和回调错误前已成功的帧。
func TestReadAll(t *testing.T) {
	c := new(readConn)
	ctx := NewConnContext(c, nil, nil)
	c.buf.WriteString("aabbc")
	read := func(ctx *ConnContext) ([]byte, bool, error) { return ctx.TryRead(2, true) }
	frames, err := ctx.ReadAll(read)
	if err != nil || len(frames) != 2 || string(frames[0]) != "aa" || string(frames[1]) != "bb" || c.buf.String() != "c" {
		t.Fatalf("frames %q, err %v", frames, err)
	}
	c.buf.WriteString("cdd")
	more, err := ctx.ReadAll(func(ctx *ConnContext) ([]byte, bool, error) {
		if c.buf.Len() == 2 {
			return nil, false, net.ErrClosed
		}
		return read(ctx)
	})
	if err != net.ErrClosed || len(more) != 1 || string(more[0]) != "cc" || string(frames[1]) != "bb" || c.buf.String() != "dd" || ctx.packetCount.Load() != 3 {
		t.Fatalf("frames %q, err %v", more, err)
	}
	_, err = ctx.ReadAll(func(ctx *ConnContext) ([]byte, bool, error) { return ctx.TryRead(2, false) })
	if err != io.ErrNoProgress {
		t.Fatalf("unexpected progress error %v", err)
	}
}

// TestTerminateScope 验证同一连接的不同事件不共享关闭请求。
func TestTerminateScope(t *testing.T) {
	c := new(pooledConn)
	c.SetContext(&ConnState{id: 1})
	first := NewConnContext(c, nil, nil)
	second := NewConnContext(c, nil, nil)
	first.Terminate()
	if !first.terminated || second.terminated {
		t.Fatal("termination escaped the current event")
	}
}
