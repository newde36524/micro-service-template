package netserver

import (
	"context"
	"runtime/debug"
	"sync"
	"time"

	"github.com/panjf2000/gnet/v2"
	"github.com/zeromicro/go-zero/core/collection"
	"github.com/zeromicro/go-zero/core/logx"
)

const DefaultTick = 2 * time.Second

type (
	CustomerHandler interface {
		OnBoot(*ConnContext)
		OnShutdown(*ConnContext)
		OnOpen(*ConnContext)
		OnClose(*ConnContext)
		OnTraffic(*ConnContext)
		OnTick(*ConnContext)
	}
	OnBoot interface {
		OnBoot(*ConnContext)
	}
	OnShutdown interface {
		OnShutdown(*ConnContext)
	}
	OnOpen interface {
		OnOpen(*ConnContext)
	}
	OnClose interface {
		OnClose(*ConnContext)
	}
	OnTraffic interface {
		OnTraffic(*ConnContext)
	}
	OnTick interface {
		OnTick(*ConnContext)
	}
)

var _ CustomerHandler = (*RootCustomerHandler)(nil)

// RootCustomerHandler gnet根事件处理器
type RootCustomerHandler struct {
	OnBootPipeline     Pipe[OnBoot]
	OnShutdownPipeline Pipe[OnShutdown]
	OnOpenPipeline     Pipe[OnOpen]
	OnClosePipeline    Pipe[OnClose]
	OnTrafficPipeline  Pipe[OnTraffic]
	OnTickPipeline     Pipe[OnTick]
}

func NewRootCustomerHandler(handlers ...any) *RootCustomerHandler {
	root := &RootCustomerHandler{
		OnBootPipeline:     new(pipeLine[OnBoot]),
		OnShutdownPipeline: new(pipeLine[OnShutdown]),
		OnOpenPipeline:     new(pipeLine[OnOpen]),
		OnClosePipeline:    new(pipeLine[OnClose]),
		OnTrafficPipeline:  new(pipeLine[OnTraffic]),
		OnTickPipeline:     new(pipeLine[OnTick]),
	}
	root.Regist(handlers...)
	return root
}

func (h *RootCustomerHandler) Regist(handlers ...any) {
	for _, handler := range handlers {
		if handler, ok := handler.(OnBoot); ok {
			h.OnBootPipeline.regist(handler)
		}
		if handler, ok := handler.(OnShutdown); ok {
			h.OnShutdownPipeline.regist(handler)
		}
		if handler, ok := handler.(OnOpen); ok {
			h.OnOpenPipeline.regist(handler)
		}
		if handler, ok := handler.(OnClose); ok {
			h.OnClosePipeline.regist(handler)
		}
		if handler, ok := handler.(OnTraffic); ok {
			h.OnTrafficPipeline.regist(handler)
		}
		if handler, ok := handler.(OnTick); ok {
			h.OnTickPipeline.regist(handler)
		}
	}
}

func (h *RootCustomerHandler) OnBoot(ctx *ConnContext) {
	h.OnBootPipeline.schedule(func(h OnBoot, ctx *ConnContext) { h.OnBoot(ctx) }, ctx)
}

func (h *RootCustomerHandler) OnShutdown(ctx *ConnContext) {
	h.OnShutdownPipeline.schedule(func(h OnShutdown, ctx *ConnContext) { h.OnShutdown(ctx) }, ctx)
}

func (h *RootCustomerHandler) OnOpen(ctx *ConnContext) {
	h.OnOpenPipeline.schedule(func(h OnOpen, ctx *ConnContext) { h.OnOpen(ctx) }, ctx)
}

func (h *RootCustomerHandler) OnClose(ctx *ConnContext) {
	h.OnClosePipeline.schedule(func(h OnClose, ctx *ConnContext) { h.OnClose(ctx) }, ctx)
}

func (h *RootCustomerHandler) OnTraffic(ctx *ConnContext) {
	h.OnTrafficPipeline.schedule(func(h OnTraffic, ctx *ConnContext) { h.OnTraffic(ctx) }, ctx)
}

func (h *RootCustomerHandler) OnTick(ctx *ConnContext) {
	h.OnTickPipeline.schedule(func(h OnTick, ctx *ConnContext) { h.OnTick(ctx) }, ctx)
}

// RecoverHandler 异常兜底(通用能力)
type RecoverHandler struct {
}

func newRecoverHandler() *RecoverHandler {
	return &RecoverHandler{}
}

func (h *RecoverHandler) recover() {
	if err := recover(); err != nil {
		logx.WithContext(context.Background()).Errorf(string(debug.Stack()))
		logx.WithContext(context.Background()).Errorf("[RecoverHandler] recover err:", err)
	}
}

func (h *RecoverHandler) OnBoot(ctx *ConnContext) {
	defer h.recover()
	ctx.next()
}

func (h *RecoverHandler) OnShutdown(ctx *ConnContext) {
	defer h.recover()
	ctx.next()
}

func (h *RecoverHandler) OnOpen(ctx *ConnContext) {
	defer h.recover()
	ctx.next()
}

func (h *RecoverHandler) OnClose(ctx *ConnContext) {
	defer h.recover()
	ctx.next()
}

func (h *RecoverHandler) OnTraffic(ctx *ConnContext) {
	defer h.recover()
	ctx.next()
}

func (h *RecoverHandler) OnTick(ctx *ConnContext) {
	defer h.recover()
	ctx.next()
}

// ConnMapHandler 维护连接池(通用能力)
type ConnMapHandler struct {
}

func newConnMapHandler() *ConnMapHandler {
	return &ConnMapHandler{}
}

// OnOpen 独占远端地址，旧连接未完成解绑时拒绝复用。
func (*ConnMapHandler) OnOpen(ctx *ConnContext) {
	c := ctx.RawConn()
	addr := c.RemoteAddr().String()
	if _, loaded := ctx.Engin().connMap.LoadOrStore(addr, c); loaded {
		_ = c.Close()
		return
	}
	ctx.WithValue(addr, c)
	ctx.Next()
}

// ownsAddress 判断当前事件是否来自地址对应的连接实例。
func (*ConnMapHandler) ownsAddress(ctx *ConnContext) bool {
	c := ctx.RawConn()
	owner, ok := ctx.Engin().connMap.Load(c.RemoteAddr().String())
	return ok && owner == c
}

// OnTraffic 阻止已被拒绝的连接在异步关闭前注册设备。
func (h *ConnMapHandler) OnTraffic(ctx *ConnContext) {
	if h.ownsAddress(ctx) {
		ctx.Next()
	}
}

// OnClose 等待下游解除设备绑定后才允许其他连接占用该地址。
func (h *ConnMapHandler) OnClose(ctx *ConnContext) {
	if !h.ownsAddress(ctx) {
		return
	}
	c := ctx.RawConn()
	defer ctx.Engin().connMap.CompareAndDelete(c.RemoteAddr().String(), c)
	ctx.Next()
}

const (
	TimingWheelNumSlots = 300
	ReadDeadline        = time.Minute //一分钟没上报数据就主动断开连接
)

var Zero = struct{}{}

// TimeoutHandler 客户端超时检测(通用能力)
type TimeoutHandler struct {
	timingWheel  *collection.TimingWheel
	readDeadline time.Duration
	eventEngine  *EventEngine
	once         sync.Once
}

func newTimeoutHandler() *TimeoutHandler {
	return &TimeoutHandler{
		readDeadline: ReadDeadline,
	}
}

func (h *TimeoutHandler) OnBoot(ctx *ConnContext) {
	defer ctx.Next()
	h.once.Do(func() {
		h.eventEngine = ctx.eventEngine
		timingWheel, err := collection.NewTimingWheel(time.Second, TimingWheelNumSlots, func(key, owner any) {
			logx.Info("[TimeoutHandler] timingWheel trigger:", key)
			conn, ok := h.eventEngine.connMap.Load(key)
			if !ok || conn != owner {
				return
			}
			if c, ok := conn.(gnet.Conn); ok {
				logx.Info("[TimeoutHandler] timingWheel trigger:", key)
				err := c.Close()
				if err != nil {
					logx.WithContext(context.Background()).WithFields(logx.Field("key", key)).
						Errorf("[TimeoutHandler] timingWheel trigger, close conn err:", err)
				}
			}
		})
		if err != nil {
			panic(err)
		}
		h.timingWheel = timingWheel
	})
}

func (h *TimeoutHandler) OnOpen(ctx *ConnContext) {
	defer ctx.next()
	key, value := ctx.RawConn().RemoteAddr().String(), ctx.RawConn()
	err := h.timingWheel.SetTimer(key, value, h.readDeadline)
	logx.Info("[TimeoutHandler] OnOpen timingWheel.SetTimer:", key)
	if err != nil {
		logx.WithContext(context.Background()).WithFields(logx.Field("key", key)).
			Errorf("[TimeoutHandler] OnOpen timingWheel SetTimer err:", err)
	}
}

func (h *TimeoutHandler) OnTraffic(ctx *ConnContext) {
	defer ctx.next()
	key := ctx.RawConn().RemoteAddr().String()
	err := h.timingWheel.SetTimer(key, ctx.RawConn(), h.readDeadline)
	logx.Info("[TimeoutHandler] OnTraffic timingWheel.SetTimer:", key)
	if err != nil {
		logx.WithContext(context.Background()).WithFields(logx.Field("key", key)).
			Errorf("[TimeoutHandler] OnTraffic timingWheel SetTimer err:", err)
	}
}

func (h *TimeoutHandler) OnClose(ctx *ConnContext) {
	defer ctx.next()
	key := ctx.RawConn().RemoteAddr().String()
	err := h.timingWheel.RemoveTimer(key)
	logx.Info("[TimeoutHandler] OnClose timingWheel.RemoveTimer:", key)
	if err != nil {
		logx.WithContext(context.Background()).WithFields(logx.Field("key", key)).
			Errorf("[TimeoutHandler] OnClose timingWheel RemoveTimer err:", err)
	}
}
