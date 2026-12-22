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

// OnOpen 为新连接分配实例内唯一编号，后续事件通过 State 读取。
func (*ConnMapHandler) OnOpen(ctx *ConnContext) {
	defer ctx.Next()
	e := ctx.Engin()
	id := e.nextID.Add(1)
	ctx.RawConn().SetContext(&ConnState{id: id})
	e.connMap.Store(id, ctx.RawConn())
}

// OnClose 先使旧编号失效，再清理定时器和业务绑定。
func (*ConnMapHandler) OnClose(ctx *ConnContext) {
	if ctx.Engin().connMap.CompareAndDelete(ctx.State().ID(), ctx.RawConn()) {
		ctx.Next()
	}
}

const (
	TimingWheelNumSlots = 300
	ReadDeadline        = time.Minute //一分钟没上报数据就主动断开连接
)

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
		timingWheel, err := collection.NewTimingWheel(time.Second, TimingWheelNumSlots, h.expire)
		if err != nil {
			panic(err)
		}
		h.timingWheel = timingWheel
	})
}

// expire 按时间轮中的连接编号查找并关闭空闲连接，已离线的编号直接忽略。
func (h *TimeoutHandler) expire(key, _ any) {
	conn, ok := h.eventEngine.connMap.Load(key)
	if !ok {
		return
	}
	if c, ok := conn.(gnet.Conn); ok {
		if err := c.Close(); err != nil {
			logx.Errorf("关闭空闲连接 %v 失败: %v", key, err)
		}
	}
}

// OnOpen 为新连接启动空闲计时。
func (h *TimeoutHandler) OnOpen(ctx *ConnContext) {
	h.reset(ctx)
	ctx.Next()
}

// reset 按连接编号独立计时，调度失败时记录错误。
func (h *TimeoutHandler) reset(ctx *ConnContext) {
	id := ctx.State().ID()
	if err := h.timingWheel.SetTimer(id, nil, h.readDeadline); err != nil {
		logx.Errorf("设置连接 %d 超时失败: %v", id, err)
	}
}

// OnTraffic 收到上行数据即重置空闲计时，再交给后续处理器。
func (h *TimeoutHandler) OnTraffic(ctx *ConnContext) {
	h.reset(ctx)
	ctx.Next()
}

// OnClose 清理当前编号的超时任务。
func (h *TimeoutHandler) OnClose(ctx *ConnContext) {
	id := ctx.State().ID()
	if err := h.timingWheel.RemoveTimer(id); err != nil {
		logx.Errorf("移除连接 %d 超时失败: %v", id, err)
	}
	ctx.Next()
}

// OnShutdown 在服务停止时回收时间轮。
func (h *TimeoutHandler) OnShutdown(ctx *ConnContext) {
	h.timingWheel.Stop()
	ctx.Next()
}
