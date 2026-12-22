package svc

import (
	"micro-service-template/apps/listener/internal/config"
	"micro-service-template/apps/listener/internal/handler"
	"micro-service-template/common/netserver"
)

type ServiceContext struct {
	Config    config.Config
	NetServer netserver.NetServer
	Packets   *handler.PacketHandler // TCP 与 RPC 共享的在线设备
}

func NewServiceContext(c config.Config) *ServiceContext {
	packets := handler.NewPacketHandler()
	server := netserver.New(c.NetServer)
	server.Regist(packets)
	return &ServiceContext{
		Config:    c,
		NetServer: server,
		Packets:   packets,
	}
}
