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
	eng             gnet.Engine
	customerHandler *RootCustomerHandler
	tick            time.Duration
	nextID          atomic.Uint64 // 实例内自增连接编号，零值保留
	connMap         sync.Map      // uint64 -> gnet.Conn
}

func NewEventEngine() *EventEngine {
	return &EventEngine{
		customerHandler: NewRootCustomerHandler(newRecoverHandler(), newConnMapHandler(), newTimeoutHandler()),
		tick:            DefaultTick,
	}
}

func (e *EventEngine) Regist(handler any) {
	e.customerHandler.Regist(handler)
}

func (e *EventEngine) SetTick(tick time.Duration) {
	e.tick = tick
}

func (e *EventEngine) OnBoot(eng gnet.Engine) (action gnet.Action) {
	e.eng = eng
	e.customerHandler.OnBoot(NewConnContext(nil, e, nil))
	return
}

func (e *EventEngine) OnShutdown(eng gnet.Engine) {
	e.customerHandler.OnShutdown(NewConnContext(nil, e, nil))
}

func (e *EventEngine) OnOpen(c gnet.Conn) (out []byte, action gnet.Action) {
	e.customerHandler.OnOpen(NewConnContext(c, e, nil))
	return
}

func (e *EventEngine) OnClose(c gnet.Conn, err error) (action gnet.Action) {
	e.customerHandler.OnClose(NewConnContext(c, e, err))
	return
}

func (e *EventEngine) OnTraffic(c gnet.Conn) (action gnet.Action) {
	e.customerHandler.OnTraffic(NewConnContext(c, e, nil))
	return
}

func (e *EventEngine) OnTick() (delay time.Duration, action gnet.Action) {
	e.customerHandler.OnTick(NewConnContext(nil, e, nil))
	return e.tick, gnet.None
}
