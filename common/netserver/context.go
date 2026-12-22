package netserver

import (
	"context"

	"github.com/panjf2000/gnet/v2"
)

// ConnContext 一连接一上下文
type ConnContext struct {
	context.Context
	rawConn     gnet.Conn //原始连接
	eventEngine *EventEngine
	next        func() //执行下一个管道方法
	err         error
}

func NewConnContext(rawConn gnet.Conn, eventEngine *EventEngine, err error) *ConnContext {
	return &ConnContext{
		Context:     context.Background(),
		rawConn:     rawConn,
		eventEngine: eventEngine,
		err:         err,
	}
}

func (c *ConnContext) RawConn() gnet.Conn {
	return c.rawConn
}

func (c *ConnContext) Engin() *EventEngine {
	return c.eventEngine
}

func (c *ConnContext) Next() {
	c.next()
}

func (c *ConnContext) Err() error {
	return c.err
}

func (c *ConnContext) WithValue(key, val any) {
	if c.Context == nil {
		c.Context = context.Background()
	}
	c.Context = context.WithValue(c.Context, key, val)
}

// ConnState 存在 gnet 连接上，跨事件共享，仅供事件循环读写。
type ConnState struct {
	id   uint64 // 建连后不再改变
	Data any    // 业务处理器维护的连接状态
}

// State 返回由连接池在 OnOpen 初始化的连接状态，仅限连接事件内使用。
func (c *ConnContext) State() *ConnState { return c.rawConn.Context().(*ConnState) }

// ID 返回当前服务实例内唯一的非零连接编号。
func (s *ConnState) ID() uint64 { return s.id }
