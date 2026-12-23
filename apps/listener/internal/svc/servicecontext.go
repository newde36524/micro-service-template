package svc

import (
	"sync"

	"micro-service-template/apps/listener/internal/config"
	"micro-service-template/apps/listener/internal/handler"
	"micro-service-template/common/netserver"
)

// tcpMetrics 在进程内共享同一组监控处理器，避免重复注册指标。
var tcpMetrics = sync.OnceValues(func() (*netserver.OnlineHandler, *netserver.RecvPackHandler) {
	return netserver.NewOnlineHandler(), netserver.NewRecvPackHandler()
})

type ServiceContext struct {
	Config    config.Config
	NetServer netserver.NetServer
	Packets   *handler.PacketHandler // TCP 与 RPC 共享的在线设备
}

func NewServiceContext(c config.Config) *ServiceContext {
	packets := handler.NewPacketHandler()
	online, recv := tcpMetrics()
	server := netserver.New(c.NetServer).Regist(online, recv, packets)
	return &ServiceContext{
		Config:    c,
		NetServer: server,
		Packets:   packets,
	}
}
