package svc

import (
	"micro-service-template/apps/job/internal/config"
	"micro-service-template/internal"

	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type ServiceContext struct {
	Config           config.Config
	Redis            *redis.Redis
	AsynqServer      *asynq.Server
	*internal.Models //模型集合
}

func NewServiceContext(c config.Config) *ServiceContext {
	models := internal.NewModels(c.Cache, c.DB)

	r := redis.MustNewRedis(c.Cache[0].RedisConf)
	srvCtx := &ServiceContext{
		Config:      c,
		Redis:       r,
		AsynqServer: newAsynqServer(c),
		Models:      models,
	}

	return srvCtx
}
