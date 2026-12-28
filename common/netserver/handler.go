package netserver

import (
	"context"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/panjf2000/gnet/v2"
	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/collection"
	"github.com/zeromicro/go-zero/core/logx"
)

const DefaultTick = 2 * time.Second

type (
	CustomerHandler interface {
		OnBoot(*BaseContext)
		OnShutdown(*BaseContext)
		OnOpen(*ConnContext)
		OnClose(*ConnContext)
		OnTraffic(*ConnContext)
		OnTick(*BaseContext)
	}
	OnBoot interface {
		OnBoot(*BaseContext)
	}
	OnShutdown interface {
		OnShutdown(*BaseContext)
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
		OnTick(*BaseContext)
	}
)

var _ CustomerHandler = (*rootCustomerHandler)(nil)

// rootCustomerHandler gnet根事件处理器
type rootCustomerHandler struct {
	OnBootPipeline     Pipe[OnBoot, BaseContext]
	OnShutdownPipeline Pipe[OnShutdown, BaseContext]
	OnOpenPipeline     Pipe[OnOpen, ConnContext]
	OnClosePipeline    Pipe[OnClose, ConnContext]
	OnTrafficPipeline  Pipe[OnTraffic, ConnContext]
	OnTickPipeline     Pipe[OnTick, BaseContext]
}

func newRootCustomerHandler(handlers ...any) *rootCustomerHandler {
	root := &rootCustomerHandler{
		OnBootPipeline:     new(pipeLine[OnBoot, BaseContext]),
		OnShutdownPipeline: new(pipeLine[OnShutdown, BaseContext]),
		OnOpenPipeline:     new(pipeLine[OnOpen, ConnContext]),
		OnClosePipeline:    new(pipeLine[OnClose, ConnContext]),
		OnTrafficPipeline:  new(pipeLine[OnTraffic, ConnContext]),
		OnTickPipeline:     new(pipeLine[OnTick, BaseContext]),
	}
	root.Regist(handlers...)
	return root
}

func (h *rootCustomerHandler) Regist(handlers ...any) {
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

func (h *rootCustomerHandler) OnBoot(ctx *BaseContext) {
	h.OnBootPipeline.schedule(func(h OnBoot, ctx *BaseContext, next func()) {
		ctx.next = next
		h.OnBoot(ctx)
	}, ctx)
}

func (h *rootCustomerHandler) OnShutdown(ctx *BaseContext) {
	h.OnShutdownPipeline.schedule(func(h OnShutdown, ctx *BaseContext, next func()) {
		ctx.next = next
		h.OnShutdown(ctx)
	}, ctx)
}

func (h *rootCustomerHandler) OnOpen(ctx *ConnContext) {
	h.OnOpenPipeline.schedule(func(h OnOpen, ctx *ConnContext, next func()) {
		ctx.next = next
		h.OnOpen(ctx)
	}, ctx)
}

func (h *rootCustomerHandler) OnClose(ctx *ConnContext) {
	h.OnClosePipeline.schedule(func(h OnClose, ctx *ConnContext, next func()) {
		ctx.next = next
		h.OnClose(ctx)
	}, ctx)
}

func (h *rootCustomerHandler) OnTraffic(ctx *ConnContext) {
	h.OnTrafficPipeline.schedule(func(h OnTraffic, ctx *ConnContext, next func()) {
		if ctx.terminated {
			return
		}
		ctx.next = next
		h.OnTraffic(ctx)
	}, ctx)
}

func (h *rootCustomerHandler) OnTick(ctx *BaseContext) {
	h.OnTickPipeline.schedule(func(h OnTick, ctx *BaseContext, next func()) {
		ctx.next = next
		h.OnTick(ctx)
	}, ctx)
}

var _ CustomerHandler = (*RecoverHandler)(nil)

// RecoverHandler 异常兜底(通用能力)
type RecoverHandler struct {
}

func newRecoverHandler() *RecoverHandler {
	return &RecoverHandler{}
}

// recover 记录异常，流量处理失败时同时终止当前连接。
func (h *RecoverHandler) recover(ctx *ConnContext) {
	if err := recover(); err != nil {
		if ctx != nil {
			ctx.Terminate()
		}
		logx.Errorf("[RecoverHandler] stask %s", string(debug.Stack()))
		logx.Errorf("[RecoverHandler] recover err: %v", err)
	}
}

func (h *RecoverHandler) OnBoot(ctx *BaseContext) {
	defer h.recover(nil)
	ctx.next()
}

func (h *RecoverHandler) OnShutdown(ctx *BaseContext) {
	defer h.recover(nil)
	ctx.next()
}

func (h *RecoverHandler) OnOpen(ctx *ConnContext) {
	defer h.recover(ctx)
	ctx.next()
}

func (h *RecoverHandler) OnClose(ctx *ConnContext) {
	defer h.recover(ctx)
	ctx.next()
}

func (h *RecoverHandler) OnTraffic(ctx *ConnContext) {
	defer h.recover(ctx)
	ctx.next()
}

func (h *RecoverHandler) OnTick(ctx *BaseContext) {
	defer h.recover(nil)
	ctx.next()
}

var (
	_ OnOpen  = (*ConnMapHandler)(nil)
	_ OnClose = (*ConnMapHandler)(nil)
)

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
	conn := ctx.RawConn()
	state := &ConnState{id: id, version: new(atomic.Int64)}
	if addr := conn.RemoteAddr(); addr != nil {
		state.remoteAddr = addr.String()
	}
	conn.SetContext(state)
	e.connMap.Store(id, conn)
}

// OnClose 先使旧编号失效，再清理定时器和业务绑定。
func (*ConnMapHandler) OnClose(ctx *ConnContext) {
	if _, removed := ctx.Engin().connMap.LoadAndDelete(ctx.State().ID()); removed {
		ctx.Next()
	}
}

const (
	idleExpired         int64 = -1 // 时间轮已取得关闭权
	connectionClosed    int64 = -2 // 事件循环已收到关闭通知
	TimingWheelNumSlots       = 300
	ReadDeadline              = time.Minute // 上行空闲超时
)

var (
	_ OnBoot     = (*TimeoutHandler)(nil)
	_ OnOpen     = (*TimeoutHandler)(nil)
	_ OnTraffic  = (*TimeoutHandler)(nil)
	_ OnClose    = (*TimeoutHandler)(nil)
	_ OnShutdown = (*TimeoutHandler)(nil)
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

func (h *TimeoutHandler) OnBoot(ctx *BaseContext) {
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

// idleTimer 持有独立计数器、版本和地址快照，不引用连接或业务状态。
type idleTimer struct {
	remoteAddr string        // 超时日志使用的建连地址
	current    *atomic.Int64 // 事件循环和时间轮共享的版本
	version    int64         // 设置任务时的版本快照
}

// expire 仅当前计时版本可原子取得关闭权，忽略续期前已调度的回调。
func (h *TimeoutHandler) expire(key, value any) {
	entry, ok := h.eventEngine.connMap.Load(key)
	if !ok {
		return
	}
	timer, ok := value.(idleTimer)
	if !ok || timer.current == nil || timer.version <= 0 || !timer.current.CompareAndSwap(timer.version, idleExpired) {
		return
	}
	if c, ok := entry.(gnet.Conn); ok {
		if err := c.Close(); err != nil {
			logx.Errorf("[TimeoutHandler] 关闭空闲连接 %d remote=%s 失败: %v", key, timer.remoteAddr, err)
		}
	}
}

// OnOpen 为新连接启动空闲计时。
func (h *TimeoutHandler) OnOpen(ctx *ConnContext) { h.reset(ctx) }

// OnTraffic 在处理上行帧前续期，超时已生效时停止处理。
func (h *TimeoutHandler) OnTraffic(ctx *ConnContext) { h.reset(ctx) }

// reset 由所属事件循环串行调用，与超时回调竞争版本，续期失败则终止连接。
func (h *TimeoutHandler) reset(ctx *ConnContext) {
	state := ctx.State()
	version := state.version.Load()
	if version < 0 || !state.version.CompareAndSwap(version, version+1) {
		ctx.Terminate()
		return
	}
	timer := idleTimer{current: state.version, version: version + 1, remoteAddr: ctx.RemoteAddr()}
	if err := h.timingWheel.SetTimer(state.ID(), timer, h.readDeadline); err != nil {
		logx.Errorf("[TimeoutHandler] 设置连接 %d remote=%s 超时失败: %v", state.ID(), ctx.RemoteAddr(), err)
		ctx.Terminate()
		return
	}
	ctx.Next()
}

// OnClose 停止续期，仅在时间轮已取得关闭权时记录超时断开，然后清理计时任务。
func (h *TimeoutHandler) OnClose(ctx *ConnContext) {
	state := ctx.State()
	id := state.ID()
	if state.version.Swap(connectionClosed) == idleExpired {
		logx.Infof("[TimeoutHandler] 空闲超时，连接已断开 id=%d remote=%s", id, ctx.RemoteAddr())
	}
	if err := h.timingWheel.RemoveTimer(id); err != nil {
		logx.Errorf("[TimeoutHandler] 移除连接 %d remote=%s 超时失败: %v", id, ctx.RemoteAddr(), err)
	}
	ctx.Next()
}

// OnShutdown 在服务停止时回收时间轮。
func (h *TimeoutHandler) OnShutdown(ctx *BaseContext) {
	h.timingWheel.Stop()
	ctx.Next()
}

var (
	_ OnBoot     = (*KafkaHandler)(nil)
	_ OnShutdown = (*KafkaHandler)(nil)
)

// KafkaHandler 管理单个引擎的 Kafka 生产者。
type KafkaHandler struct {
	kafkaPusher interface { // 本引擎持有的生产者
		KPush(context.Context, string, string) error
		Close() error
	}
}

// NewKafkaHandler 根据 broker 地址、主题及可选发送配置创建处理器，默认异步批量发送。
func NewKafkaHandler(addrs []string, topic string, opts ...kq.PushOption) *KafkaHandler {
	return &KafkaHandler{
		kafkaPusher: kq.NewPusher(addrs, topic, opts...),
	}
}

// OnBoot 为当前引擎安装生产者后继续启动链。
func (h *KafkaHandler) OnBoot(ctx *BaseContext) {
	ctx.SetQueuePusher(h.kafkaPusher.KPush)
	ctx.Next()
}

// OnShutdown 在下游退出后卸载生产者，关闭失败时记录日志。
func (h *KafkaHandler) OnShutdown(ctx *BaseContext) {
	defer h.close(ctx)
	ctx.Next()
}

// close 等待当前引擎的推送返回后关闭生产者。
func (h *KafkaHandler) close(ctx *BaseContext) {
	ctx.SetQueuePusher(nil)
	err := h.kafkaPusher.Close()
	if err != nil {
		logx.Errorf("[KafkaHandler] OnShutdown h.pusher.Close err: %v", err)
	}
}
