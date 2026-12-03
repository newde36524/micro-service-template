// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package config

import (
	"micro-service-template/internal/conf"

	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	service.ServiceConf

	SysRPC zrpc.RpcClientConf
	DB     conf.DBConf
	Cache  cache.CacheConf
}
