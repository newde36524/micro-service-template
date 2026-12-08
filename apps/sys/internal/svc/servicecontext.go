package svc

import (
	"micro-service-template/apps/sys/internal/config"
	"micro-service-template/common/producer"
	"micro-service-template/internal"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

type ServiceContext struct {
	Config           config.Config
	Redis            *redis.Redis
	producerSrv      *producer.ProducerSrv
	*internal.Models //模型集合
}

func NewServiceContext(c config.Config) *ServiceContext {
	producerSrv := producer.NewProducer(producer.NewAsynqClient(c.Cache[0].RedisConf))
	r := redis.MustNewRedis(c.Cache[0].RedisConf)
	return &ServiceContext{
		Config:      c,
		Redis:       r,
		producerSrv: producerSrv,
		Models:      internal.NewModels(c.Cache, c.DB),
	}
}
