package config

import (
	"micro-service-template/common/netserver"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	NetServer netserver.NetConfig
	KqPusher  KqPusher
}

type KqPusher struct {
	Addrs []string
	Topic string
}
