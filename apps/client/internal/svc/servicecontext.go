// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"micro-service-template/apps/client/internal/config"
	"micro-service-template/apps/listener/client/listener"
	"micro-service-template/apps/sys/client/demorpc"
	"micro-service-template/common/producer"
	"micro-service-template/internal"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config           config.Config
	Redis            *redis.Redis
	DemoRPC          demorpc.DemoRPC
	ListenerRPC      listener.Listener // 按设备 ID 下发数据
	producerSrv      *producer.ProducerSrv
	*internal.Models //模型集合
}

func NewServiceContext(c config.Config) *ServiceContext {
	producerSrv := producer.NewProducer(producer.NewAsynqClient(c.Cache[0].RedisConf))
	r := redis.MustNewRedis(c.Cache[0].RedisConf)
	zrpcClient := zrpc.MustNewClient(c.SysRPC)
	return &ServiceContext{
		Config:      c,
		Redis:       r,
		DemoRPC:     demorpc.NewDemoRPC(zrpcClient),
		ListenerRPC: listener.NewListener(zrpc.MustNewClient(c.ListenerRPC)),
		producerSrv: producerSrv,
		Models:      internal.NewModels(c.Cache, c.DB),
	}
}
