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
