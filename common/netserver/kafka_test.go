package netserver

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/panjf2000/gnet/v2"
)

// queueProbe 模拟生产者并记录下游生命周期事件。
type queueProbe struct {
	boots, stops, closes int
	key, value           string
}

// KPush 记录消息并返回可识别的发送错误。
func (p *queueProbe) KPush(_ context.Context, k, v string) error {
	p.key, p.value = k, v
	return context.Canceled
}

// Close 记录生产者关闭次数。
func (p *queueProbe) Close() error { p.closes++; return nil }

// OnBoot 记录启动并继续管道。
func (p *queueProbe) OnBoot(c *BaseContext) { p.boots++; c.Next() }

// OnShutdown 记录停机并继续管道。
func (p *queueProbe) OnShutdown(c *BaseContext) { p.stops++; c.Next() }

// TestKafkaLifecycle 验证跨事件共享、实例隔离、错误传递及关闭后拒绝推送。
func TestKafkaLifecycle(t *testing.T) {
	e := NewEventEngine()
	p := new(queueProbe)
	e.Regist(&KafkaHandler{kafkaPusher: p}, p)
	e.OnBoot(gnet.Engine{})
	c := NewConnContext(nil, e, nil)
	if err := c.PushQueue("k", "v"); !errors.Is(err, context.Canceled) || p.key != "k" || p.value != "v" {
		t.Errorf("push %v %+v", err, p)
	}
	if err := NewBaseContext(NewEventEngine(), nil).PushQueue("x", "y"); !errors.Is(err, ErrQueuePusherNotFound) {
		t.Error("shared between engines")
	}
	e.OnShutdown(gnet.Engine{})
	if p.boots != 1 || p.stops != 1 || p.closes != 1 {
		t.Errorf("lifecycle %+v", p)
	}
	if err := c.PushQueue("k", "v"); !errors.Is(err, ErrQueuePusherNotFound) {
		t.Error("still installed")
	}
}

// TestQueueDrain 验证并发推送期间卸载需要等待所有写入返回。
func TestQueueDrain(t *testing.T) {
	e := NewEventEngine()
	ctx := NewBaseContext(e, nil)
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	ctx.SetQueuePusher(func(context.Context, string, string) error {
		started <- struct{}{}
		<-release
		return nil
	})
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- NewConnContext(nil, e, nil).PushQueue("", "data") }()
	}
	<-started
	<-started
	unloading := make(chan struct{})
	done := make(chan struct{})
	go func() {
		close(unloading)
		ctx.SetQueuePusher(nil)
		close(done)
	}()
	<-unloading
	select {
	case <-done:
		t.Error("unloaded while pushes were blocked")
	case <-time.After(30 * time.Millisecond):
	}
	close(release)
	<-done
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	if !errors.Is(ctx.PushQueue("", ""), ErrQueuePusherNotFound) {
		t.Error("push accepted after unload")
	}
}

// TestQueueWithoutEngine 验证没有引擎的上下文不会持有独立推送函数。
func TestQueueWithoutEngine(t *testing.T) {
	ctx := NewBaseContext(nil, nil)
	ctx.SetQueuePusher(func(context.Context, string, string) error { return nil })
	if err := ctx.PushQueue("", ""); !errors.Is(err, ErrQueuePusherNotFound) {
		t.Fatalf("unexpected error: %v", err)
	}
}
