package netserver

import (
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
