package netserver

import (
	"bytes"
	"context"
	"errors"
	"io"
	"sync/atomic"

	"github.com/panjf2000/gnet/v2"
)

var (
	// ErrQueuePusherNotFound 表示未安装或已卸载推送函数。
	ErrQueuePusherNotFound = errors.New("queue pusher is not found")
)

// QueuePusher 使用当前事件上下文发送键值，返回入队或同步写入错误。
type QueuePusher func(ctx context.Context, key, val string) error

type BaseContext struct {
	context.Context
	next        func() //执行下一个管道方法
	eventEngine *EventEngine
	err         error
}

func NewBaseContext(eventEngine *EventEngine, err error) *BaseContext {
	return &BaseContext{
		Context:     context.Background(),
		eventEngine: eventEngine,
		err:         err,
	}
}

func (c *BaseContext) Engin() *EventEngine {
	return c.eventEngine
}

func (c *BaseContext) Next() {
	c.next()
}

func (c *BaseContext) Err() error {
	return c.err
}

func (c *BaseContext) WithValue(key, val any) {
	if c.Context == nil {
		c.Context = context.Background()
	}
	c.Context = context.WithValue(c.Context, key, val)
}

// SetQueuePusher 为所属引擎安装并发安全的推送函数，传 nil 卸载，无引擎时忽略。
// 替换会等待在途推送结束，推送回调内不得重入队列方法。
func (c *BaseContext) SetQueuePusher(queuePusher QueuePusher) {
	c.eventEngine.setQueuePusher(queuePusher)
}

// PushQueue 向当前引擎推送键值，未配置时返回 ErrQueuePusherNotFound，否则透传推送结果。
func (c *BaseContext) PushQueue(key, val string) error {
	return c.eventEngine.pushQueue(c, key, val)
}

// ConnContext 每次事件独立的管道上下文。
type ConnContext struct {
	BaseContext
	terminated  bool          // 当前流量事件是否请求关闭连接
	packetCount atomic.Uint64 // 本次流量事件已拆出的完整上行帧数
	state       *ConnState    // 写失败同步关闭后仍可读取本次事件状态
	rawConn     gnet.Conn     // 原始连接
}

func NewConnContext(rawConn gnet.Conn, eventEngine *EventEngine, err error) *ConnContext {
	return &ConnContext{
		BaseContext: BaseContext{
			Context:     context.Background(),
			eventEngine: eventEngine,
			err:         err,
		},
		rawConn: rawConn,
	}
}

// TryRead 预读 n 字节，视图仅在下次缓冲操作前有效。整帧消费返回独立副本，失败不计数。
func (c *ConnContext) TryRead(n int, isFullyReadOne bool) ([]byte, bool, error) {
	if n <= 0 || c.rawConn == nil || c.rawConn.InboundBuffered() < n { //避免网络拆包
		return nil, false, nil
	}
	data, err := c.rawConn.Peek(n)
	if err != nil {
		return nil, false, err
	}
	if isFullyReadOne {
		data = bytes.Clone(data)
		consumed, err := c.rawConn.Discard(n)
		if err != nil {
			return nil, false, err
		}
		if consumed != n {
			return nil, false, io.ErrUnexpectedEOF
		}
		c.packetCount.Add(1)
	}
	return data, true, nil
}

// ReadAll 收集回调成功消费的帧，半包停止，错误或未推进时返回此前的帧和错误。
func (c *ConnContext) ReadAll(fn func(ctx *ConnContext) ([]byte, bool, error)) (result [][]byte, err error) {
	for c.rawConn != nil {
		before := c.rawConn.InboundBuffered()
		if before == 0 {
			break
		}
		data, ok, err := fn(c)
		if err != nil {
			return result, err
		}
		if !ok {
			break
		}
		if c.rawConn.InboundBuffered() >= before { //核心防御检查，如果fn中确实消费了数据，那么必定是小于before
			return result, io.ErrNoProgress
		}
		result = append(result, data)
	}
	return
}

func (c *ConnContext) RawConn() gnet.Conn {
	return c.rawConn
}

// ConnState 存在 gnet 连接上，跨事件共享，仅供事件循环读写。
type ConnState struct {
	remoteAddr string        // 建连时保存的客户端地址，包含 IP 和端口
	version    *atomic.Int64 // 空闲计时版本，负数表示已决定关闭
	id         uint64        // 建连后不再改变
	Data       any           // 业务处理器维护的连接状态
}

// State 返回由连接池在 OnOpen 初始化的连接状态，仅限连接事件内使用。
func (c *ConnContext) State() *ConnState {
	if c.state == nil {
		c.state = c.rawConn.Context().(*ConnState)
	}
	return c.state
}

// RemoteAddr 返回建连时的客户端地址，底层未提供地址时返回空字符串。
func (c *ConnContext) RemoteAddr() string { return c.State().remoteAddr }

// ID 返回当前服务实例内唯一的非零连接编号。
func (s *ConnState) ID() uint64 { return s.id }

// Terminate 标记当前连接，由事件循环在本次流量回调结束时关闭当前连接。
func (c *ConnContext) Terminate() { c.terminated = true }
