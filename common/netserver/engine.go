package netserver

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/panjf2000/gnet/v2"
)

type TimingMiddle struct{}

var _ gnet.EventHandler = (*EventEngine)(nil)

type EventEngine struct {
	lifecycle       sync.Mutex   // 保护引擎发布与提前停止
	eng             *gnet.Engine // OnBoot 发布后可停止
	stopping        bool         // Stop 已请求停止
	queueMu         sync.RWMutex // 读锁覆盖推送调用，写锁等待在途调用退出
	queuePusher     QueuePusher  // 本实例各事件共享的推送函数
	customerHandler *rootCustomerHandler
	tick            time.Duration
	nextID          atomic.Uint64 // 实例内自增连接编号，零值保留
	connMap         sync.Map      // uint64 -> gnet.Conn
}

func NewEventEngine() *EventEngine {
	return &EventEngine{
		customerHandler: newRootCustomerHandler(newRecoverHandler(), newConnMapHandler(), newTimeoutHandler()),
		tick:            DefaultTick,
	}
}

// setQueuePusher 等待在途推送结束后替换推送函数，传 nil 卸载，空引擎忽略安装。
func (e *EventEngine) setQueuePusher(push QueuePusher) {
	if e == nil {
		return
	}
	e.queueMu.Lock()
	e.queuePusher = push
	e.queueMu.Unlock()
}

// pushQueue 使用事件上下文推送键值，未安装时返回 ErrQueuePusherNotFound，否则透传推送结果。
func (e *EventEngine) pushQueue(ctx context.Context, key, val string) error {
	if e == nil {
		return ErrQueuePusherNotFound
	}
	e.queueMu.RLock()
	defer e.queueMu.RUnlock()
	if e.queuePusher == nil {
		return ErrQueuePusherNotFound
	}
	return e.queuePusher(ctx, key, val)
}

func (e *EventEngine) Regist(handlers ...any) {
	e.customerHandler.Regist(handlers...)
}

func (e *EventEngine) SetTick(tick time.Duration) {
	e.tick = tick
}

func (e *EventEngine) OnBoot(eng gnet.Engine) (action gnet.Action) {
	e.lifecycle.Lock()
	if e.stopping {
		e.lifecycle.Unlock()
		return gnet.Shutdown
	}
	e.eng = &eng
	e.lifecycle.Unlock()
	e.customerHandler.OnBoot(NewBaseContext(e, nil))
	return
}

func (e *EventEngine) OnShutdown(eng gnet.Engine) {
	e.customerHandler.OnShutdown(NewBaseContext(e, nil))
}

func (e *EventEngine) OnOpen(c gnet.Conn) (out []byte, action gnet.Action) {
	ctx := NewConnContext(c, e, nil)
	e.customerHandler.OnOpen(ctx)
	if ctx.terminated {
		return nil, gnet.Close
	}
	return
}

func (e *EventEngine) OnClose(c gnet.Conn, err error) (action gnet.Action) {
	e.customerHandler.OnClose(NewConnContext(c, e, err))
	return
}

// OnTraffic 处理当前连接的流量，仅在本次管道请求终止时返回关闭动作。
func (e *EventEngine) OnTraffic(c gnet.Conn) gnet.Action {
	ctx := NewConnContext(c, e, nil)
	e.customerHandler.OnTraffic(ctx)
	if ctx.terminated {
		return gnet.Close
	}
	return gnet.None
}

func (e *EventEngine) OnTick() (delay time.Duration, action gnet.Action) {
	e.customerHandler.OnTick(NewBaseContext(e, nil))
	return e.tick, gnet.None
}
