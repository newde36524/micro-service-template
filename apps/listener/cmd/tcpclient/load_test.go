package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"micro-service-template/apps/listener/internal/protocol"
)

// TestSchedule 用虚拟时间验证首拨与重连共用限速，失败不会阻塞新设备。
func TestSchedule(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		var stats counters
		start := time.Now()
		calls := make(chan time.Duration, 20)
		dial := func(context.Context, string, string) (net.Conn, error) {
			calls <- time.Since(start)
			return nil, io.EOF
		}
		done := make(chan struct{})
		go func() { defer close(done); schedule(ctx, options{clients: 6, rate: 1, id: "d"}, dial, &stats) }()
		time.Sleep(9500 * time.Millisecond)
		cancel()
		<-done
		close(calls)
		n := 0
		for at := range calls {
			if at != time.Duration(n)*time.Second {
				t.Fatal(at, n)
			}
			n++
		}
		s := stats.snapshot()
		if n != 10 || s.dialErrors != 10 || s.retries != 4 {
			t.Fatal(n, s)
		}
	})
}

// reply 按下行协议向模拟连接发送一帧。
func reply(t *testing.T, c net.Conn, code uint16, data string) {
	t.Helper()
	if err := writeFrame(c, protocol.Encode(protocol.Packet{Header: protocol.Header{Code: code, Dst: protocol.Downlink}, Data: []byte(data)})); err != nil {
		t.Fatal(err)
	}
}

// receive 从模拟设备读取一帧并核对功能码。
func receive(t *testing.T, c net.Conn, code uint16) string {
	t.Helper()
	p, err := protocol.Read(c, protocol.Uplink)
	if err != nil || p.Code != code {
		t.Fatal(p, err)
	}
	return string(p.Data)
}

// TestDevices 验证错误注册、独立重连、下发、心跳、断线及取消时的快照。
func TestDevices(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		peers := make(chan net.Conn, 5)
		dial := func(context.Context, string, string) (net.Conn, error) {
			c, p := net.Pipe()
			peers <- p
			return c, nil
		}
		var stats counters
		done := make(chan struct{})
		go func() {
			defer close(done)
			schedule(ctx, options{clients: 2, rate: 2, id: "dev", heartbeat: time.Second}, dial, &stats)
		}()
		a := <-peers
		if receive(t, a, protocol.Register) != "dev_1" {
			t.Fatal("first ID")
		}
		reply(t, a, protocol.Register, "dev_1")
		b := <-peers
		if receive(t, b, protocol.Register) != "dev_2" {
			t.Fatal("second ID")
		}
		reply(t, b, protocol.Register, "wrong")
		for range 3 {
			receive(t, a, protocol.Heartbeat)
			reply(t, a, protocol.Data, "hello")
			time.Sleep(5 * time.Millisecond)
			reply(t, a, protocol.Heartbeat, "")
		}
		c := <-peers
		if receive(t, c, protocol.Register) != "dev_2" {
			t.Fatal("retry ID")
		}
		reply(t, c, protocol.Register, "dev_2")
		synctest.Wait()
		_ = a.Close()
		synctest.Wait()
		cancel()
		<-done
		s := stats.snapshot()
		if s.online != 1 || s.peak != 2 || s.registered != 2 || s.registerErrors != 1 || s.retries != 1 || s.sessionErrors != 1 || s.sent != 3 || s.acks != 3 || s.data != 3 || s.maxRTT != 5*time.Millisecond || s.totalRTT != 15*time.Millisecond {
			t.Fatal(s)
		}
	})
}

// TestPendingHeartbeat 验证下发不延长超时，未确认期间不补发心跳。
func TestPendingHeartbeat(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var stats counters
		c, p := net.Pipe()
		result := make(chan error, 1)
		go func() { result <- session(t.Context(), c, time.Second, &stats) }()
		receive(t, p, protocol.Heartbeat)
		start := time.Now()
		time.Sleep(9 * time.Second)
		reply(t, p, protocol.Data, "hello")
		if err := <-result; !errors.Is(err, os.ErrDeadlineExceeded) || time.Since(start) != 10*time.Second {
			t.Fatal(err, time.Since(start))
		}
		if s := stats.snapshot(); s.sent != 1 || s.acks != 0 || s.data != 1 {
			t.Fatal(s)
		}
	})
}

// shortWriter 模拟底层返回短写但未报告错误。
type shortWriter struct{ net.Conn }

// Write 模拟仅写入部分数据。
func (shortWriter) Write(b []byte) (int, error) { return len(b) - 1, nil }

// TestSessionErrors 验证短写和方向错误会结束会话。
func TestSessionErrors(t *testing.T) {
	if !errors.Is(writeFrame(shortWriter{}, []byte("abc")), io.ErrShortWrite) {
		t.Fatal("short write")
	}
	c, p := net.Pipe()
	defer func() { _ = p.Close() }()
	result := make(chan error, 1)
	go func() { result <- session(t.Context(), c, time.Minute, new(counters)) }()
	if err := writeFrame(p, protocol.Encode(protocol.Packet{Header: protocol.Header{Code: protocol.Heartbeat, Dst: protocol.Uplink}})); err != nil {
		t.Fatal(err)
	}
	if err := <-result; !errors.Is(err, protocol.ErrFrame) {
		t.Fatal(err)
	}
}

// TestReport 验证实际时间窗口、无样本展示和累计延迟。
func TestReport(t *testing.T) {
	s := totals{sent: 5, acks: 4, totalRTT: 12 * time.Millisecond, maxRTT: 6 * time.Millisecond}
	line := s.report("test", totals{sent: 1, acks: 1}, 2*time.Second)
	for _, part := range []string{"发送QPS=2.00", "应答QPS=1.50", "平均RTT=3ms", "最大RTT=6ms"} {
		if !strings.Contains(line, part) {
			t.Fatal(line)
		}
	}
	if !strings.Contains((totals{}).report("test", totals{}, time.Second), "平均RTT=- 最大RTT=-") {
		t.Fatal("empty")
	}
}

// TestStop 验证取消能同时唤醒拨号、注册读写、重连和调度等待。
func TestStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 1500*time.Millisecond)
		defer cancel()
		calls := make(chan int, 4)
		for i := range 4 {
			calls <- i
		}
		dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
			switch <-calls {
			case 0:
				return nil, io.EOF
			case 1:
				<-ctx.Done()
				return nil, ctx.Err()
			case 2:
				c, _ := net.Pipe()
				return c, nil
			default:
				c, p := net.Pipe()
				go func() { _, _ = protocol.Read(p, protocol.Uplink) }()
				return c, nil
			}
		}
		var lines []string
		run(ctx, options{clients: 4, rate: 10, id: "dev"}, dial, func(v ...any) { lines = append(lines, fmt.Sprint(v...)) })
		if len(lines) != 2 || !strings.HasPrefix(lines[1], "[结束]") || !strings.Contains(lines[1], "拨号错误=1 注册错误=0 会话错误=0") {
			t.Fatal(lines)
		}
	})
}
