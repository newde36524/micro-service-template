package main

import (
	"fmt"
	"sync"
	"time"
)

// totals 保存固定大小的全局累计值。
type totals struct {
	online, peak                              int64         // 当前和峰值已注册设备数
	registered, retries                       int64         // 累计成功注册和重新拨号次数
	sent, acks, data                          int64         // 心跳写入、心跳应答和下发帧数
	dialErrors, registerErrors, sessionErrors int64         // 按连接阶段分类的失败次数
	totalRTT, maxRTT                          time.Duration // 有效心跳累计及最大往返时间
}

// counters 保证并发更新和取样时各计数一致。
type counters struct {
	mu     sync.Mutex // 保护统计快照
	values totals     // 本轮运行的统计
}

// update 在锁内执行一次无阻塞的计数更新。
func (c *counters) update(fn func(*totals)) { c.mu.Lock(); fn(&c.values); c.mu.Unlock() }

// snapshot 返回当前各计数的一致副本。
func (c *counters) snapshot() totals { c.mu.Lock(); defer c.mu.Unlock(); return c.values }

// report 按相邻快照及实际时长计算速率，延迟使用全程有效样本。
func (s totals) report(label string, prev totals, elapsed time.Duration) string {
	avg, peak := "-", "-"
	if s.acks > 0 {
		avg = (s.totalRTT / time.Duration(s.acks)).String()
		peak = s.maxRTT.String()
	}
	seconds := max(elapsed.Seconds(), 1e-9)
	return fmt.Sprintf("[%s] 在线=%d 峰值=%d 注册=%d 重连=%d 心跳发送=%d 应答=%d 发送QPS=%.2f 应答QPS=%.2f 下发=%d 拨号错误=%d 注册错误=%d 会话错误=%d 平均RTT=%s 最大RTT=%s", label, s.online, s.peak, s.registered, s.retries, s.sent, s.acks, float64(s.sent-prev.sent)/seconds, float64(s.acks-prev.acks)/seconds, s.data, s.dialErrors, s.registerErrors, s.sessionErrors, avg, peak)
}
