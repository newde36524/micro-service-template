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
	Regist(handler any)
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
	return n.eventEngine.eng.Stop(context.Background())
}

func (n *netServerImpl) Regist(handler any) {
	n.eventEngine.Regist(handler)
}

// Send 按连接编号提交完整帧，返回离线或异步写入错误。
func (n *netServerImpl) Send(connectionID uint64, buf []byte) error {
	conn, ok := n.eventEngine.connMap.Load(connectionID)
	if !ok {
		return ErrConnNotFound
	}
	c, ok := conn.(gnet.Conn)
	if !ok {
		return ErrConnNotFound
	}
	return c.AsyncWrite(buf, nil)
}

// Close 关闭指定编号的连接，返回离线或关闭错误。
func (n *netServerImpl) Close(connectionID uint64) error {
	conn, ok := n.eventEngine.connMap.Load(connectionID)
	if !ok {
		return ErrConnNotFound
	}
	if c, ok := conn.(gnet.Conn); ok {
		return c.Close()
	}
	return ErrConnNotFound
}

// Address 监听地址
func (n *netServerImpl) Address() string {
	return fmt.Sprintf("%s://%s", n.network, n.listenOn)
}
