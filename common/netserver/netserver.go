package netserver

import (
	"context"
	"errors"
	"fmt"

	"github.com/panjf2000/gnet/v2"
	"github.com/zeromicro/go-zero/core/logx"
)

var (
	_               NetServer = (*netServerImpl)(nil)
	ErrConnNotFound           = errors.New("conn is not found")
)

type NetServer interface {
	Start() error //开始监听
	Stop() error  //关闭监听
	Regist(handlers ...any) NetServer
	Send(connectionID uint64, data []byte) error
	Close(connectionID uint64) error
}

type netServerImpl struct {
	network     string
	listenOn    string
	eventEngine *EventEngine
	config      NetConfig
}

func New(config NetConfig) NetServer {
	return &netServerImpl{
		network:     config.Network,
		listenOn:    config.ListenOn,
		eventEngine: NewEventEngine(),
		config:      config,
	}
}

func (n *netServerImpl) Start() error {
	logx.Info("server starting")
	return gnet.Run(n.eventEngine,
		n.Address(),
		gnet.WithMulticore(n.config.Multicore),
		gnet.WithTicker(true),
		gnet.WithReuseAddr(true),
		gnet.WithReusePort(true),
	)
}

func (n *netServerImpl) Stop() error {
	e := n.eventEngine
	e.lifecycle.Lock()
	e.stopping = true
	eng := e.eng
	e.lifecycle.Unlock()
	if eng == nil {
		return nil
	}
	return eng.Stop(context.Background())
}

func (n *netServerImpl) Regist(handlers ...any) NetServer {
	n.eventEngine.Regist(handlers...)
	return n
}

func (n *netServerImpl) getConn(connectionID uint64) (gnet.Conn, error) {
	conn, ok := n.eventEngine.connMap.Load(connectionID)
	if !ok {
		return nil, ErrConnNotFound
	}
	c, ok := conn.(gnet.Conn)
	if !ok {
		return nil, ErrConnNotFound
	}
	return c, nil
}

// Send 按编号异步提交一次完整帧，返回离线或提交错误。提交后调用方不得复用帧内存。
func (n *netServerImpl) Send(connectionID uint64, buf []byte) error {
	c, err := n.getConn(connectionID)
	if err != nil {
		return err
	}
	return c.AsyncWrite(buf, nil)
}

// Close 关闭指定编号的连接，返回离线或关闭错误。
func (n *netServerImpl) Close(connectionID uint64) error {
	c, err := n.getConn(connectionID)
	if err != nil {
		return err
	}
	return c.Close()
}

// Address 监听地址
func (n *netServerImpl) Address() string {
	return fmt.Sprintf("%s://%s", n.network, n.listenOn)
}
