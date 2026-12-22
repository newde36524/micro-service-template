package config

import (
	"micro-service-template/internal/conf"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	Auth struct {
		AccessSecret string
		AccessExpire int64
	}
	SysRPC      zrpc.RpcClientConf
	ListenerRPC zrpc.RpcClientConf // TCP 设备下发服务地址
	Cache       cache.CacheConf
	DB          conf.DBConf
}
