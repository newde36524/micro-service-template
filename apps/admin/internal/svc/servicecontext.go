// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"micro-service-template/apps/admin/internal/config"
	"micro-service-template/apps/admin/internal/middleware"
	"micro-service-template/apps/sys/client/demorpc"
	"micro-service-template/common/producer"
	"micro-service-template/internal"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config           config.Config
	AdminAuth        rest.Middleware
	Redis            *redis.Redis
	DemoRPC          demorpc.DemoRPC
	producerSrv      *producer.ProducerSrv
	*internal.Models //模型集合
}

func NewServiceContext(c config.Config) *ServiceContext {
	producerSrv := producer.NewProducer(producer.NewAsynqClient(c.Cache[0].RedisConf))
	r := redis.MustNewRedis(c.Cache[0].RedisConf)
	zrpcClient := zrpc.MustNewClient(c.SysRPC)
	return &ServiceContext{
		Config:      c,
		AdminAuth:   middleware.NewAdminAuthMiddleware().Handle,
		Redis:       r,
		DemoRPC:     demorpc.NewDemoRPC(zrpcClient),
		producerSrv: producerSrv,
		Models:      internal.NewModels(c.Cache, c.DB),
	}
}
