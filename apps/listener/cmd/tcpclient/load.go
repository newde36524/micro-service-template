package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"micro-service-template/apps/listener/internal/protocol"
)

// dialFunc 使用可取消的上下文连接目标 TCP 地址。
type dialFunc func(context.Context, string, string) (net.Conn, error)

// runLoad 在中断、终止信号或到期时停止所有设备并输出最终统计。
func runLoad(o options) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if o.duration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, o.duration)
		defer cancel()
	}
	dialer := net.Dialer{Timeout: 5 * time.Second}
	run(ctx, o, dialer.DialContext, log.Print)
}

// run 按实际经过时间定期汇总，所有连接退出后报告累计值。
func run(ctx context.Context, o options, dial dialFunc, output func(...any)) {
	var stats counters
	start := time.Now()
	previous := start
	var last totals
	done := make(chan struct{})
	go func() { defer close(done); schedule(ctx, o, dial, &stats) }()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-done:
			output(stats.snapshot().report("结束", totals{}, time.Since(start)))
			return
		case <-tick.C:
			now := time.Now()
			current := stats.snapshot()
			output(current.report("压测", last, now.Sub(previous)))
			previous, last = now, current
		}
	}
}

// schedule 在同一时间线上放行新设备与重连，不积攒空闲期间的拨号额度。
func schedule(ctx context.Context, o options, dial dialFunc, stats *counters) {
	retry := make(chan string)
	var workers sync.WaitGroup
	defer workers.Wait()
	spacing := (time.Second-1)/time.Duration(o.rate) + 1
	timer := time.NewTimer(0)
	defer timer.Stop()
	started := 0
	lastRetry := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		var id string
		// 首次拨号和重连都有积压时交替放行，避免一方饥饿。
		if started == o.clients {
			select {
			case <-ctx.Done():
				return
			case id = <-retry:
			}
		} else if !lastRetry {
			select {
			case id = <-retry:
			default:
			}
		}
		if ctx.Err() != nil {
			return
		}
		lastRetry = id != ""
		if lastRetry {
			stats.update(func(s *totals) { s.retries++ })
		} else {
			started++
			id = o.deviceID(started)
		}
		workers.Go(func() {
			attempt(ctx, o, id, dial, stats)
			if ctx.Err() != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(3 * time.Second):
			}
			select {
			case retry <- id:
			case <-ctx.Done():
			}
		})
		timer.Reset(spacing)
	}
}

// attempt 完成一次拨号及会话，按失败阶段计数，取消时关闭连接以唤醒读写。
func attempt(ctx context.Context, o options, id string, dial dialFunc, stats *counters) {
	c, err := dial(ctx, "tcp", o.addr)
	if err != nil {
		if ctx.Err() == nil {
			stats.update(func(s *totals) { s.dialErrors++ })
		}
		return
	}
	defer func() { _ = c.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = c.Close() })
	defer stop()
	if err = register(c, id); err != nil {
		if ctx.Err() == nil {
			stats.update(func(s *totals) { s.registerErrors++ })
		}
		return
	}
	if ctx.Err() != nil {
		return
	}
	stats.update(func(s *totals) {
		s.registered++
		s.online++
		s.peak = max(s.peak, s.online)
	})
	_ = session(ctx, c, o.heartbeat, stats)
	// 取消时保留停止前在线数，不把主动清理记为断线。
	if ctx.Err() == nil {
		stats.update(func(s *totals) {
			s.online--
			s.sessionErrors++
		})
	}
}

// incoming 只保留校验后的功能码、读完时间和错误，不缓存下发正文。
type incoming struct {
	code uint16    // 下行功能码
	at   time.Time // 完整帧到达时间
	err  error     // 读帧失败原因
}

// session 在已注册连接上保活，返回取消、协议或网络错误，退出前回收读循环。
func session(ctx context.Context, c net.Conn, interval time.Duration, stats *counters) error {
	events := make(chan incoming)
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			p, err := protocol.Read(c, protocol.Downlink)
			select {
			case events <- incoming{p.Code, time.Now(), err}:
			case <-stop:
				return
			}
			if err != nil {
				return
			}
		}
	}()
	defer func() {
		close(stop)
		_ = c.Close()
		<-done
	}()
	frame := protocol.Encode(protocol.Packet{Header: protocol.Header{Code: protocol.Heartbeat, Dst: protocol.Uplink}})
	tick := time.NewTicker(interval)
	defer tick.Stop()
	var sent time.Time
	// 每个连接复用一个超时计时器，空闲时关闭对应的 select 分支。
	deadline := time.NewTimer(10 * time.Second)
	deadline.Stop()
	defer deadline.Stop()
	var timeout <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timeout:
			return os.ErrDeadlineExceeded
		case <-tick.C:
			if !sent.IsZero() {
				continue
			}
			if err := c.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
				return err
			}
			sent = time.Now()
			if err := writeFrame(c, frame); err != nil {
				return err
			}
			stats.update(func(s *totals) { s.sent++ })
			deadline.Reset(time.Until(sent.Add(10 * time.Second)))
			timeout = deadline.C
		case event := <-events:
			if event.err != nil {
				return event.err
			}
			switch event.code {
			case protocol.Data:
				stats.update(func(s *totals) { s.data++ })
			case protocol.Heartbeat:
				if sent.IsZero() || event.at.Before(sent) {
					return protocol.ErrFrame
				}
				elapsed := event.at.Sub(sent)
				if elapsed >= 10*time.Second {
					return os.ErrDeadlineExceeded
				}
				stats.update(func(s *totals) {
					s.acks++
					s.totalRTT += elapsed
					s.maxRTT = max(s.maxRTT, elapsed)
				})
				sent = time.Time{}
				deadline.Stop()
				timeout = nil
			default:
				return protocol.ErrFrame
			}
		}
	}
}
