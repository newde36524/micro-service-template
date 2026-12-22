package svc

import (
	"micro-service-template/apps/listener/internal/config"
	"micro-service-template/common/netserver"
)

type ServiceContext struct {
	Config    config.Config
	NetServer netserver.NetServer
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:    c,
		NetServer: netserver.New(c.NetServer),
	}
}
