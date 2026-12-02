// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"micro-service-template/apps/admin/internal/config"
	"micro-service-template/apps/admin/internal/middleware"
	"micro-service-template/internal"

	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type ServiceContext struct {
	Config           config.Config
	AdminAuth        rest.Middleware
	Redis            *redis.Redis
	AsynqServer      *asynq.Server
	*internal.Models //模型集合
}

func NewServiceContext(c config.Config) *ServiceContext {
	r := redis.MustNewRedis(c.Cache[0].RedisConf)
	return &ServiceContext{
		Config: c,
		Redis:  r,
		Models: internal.NewModels(c.Cache, c.DB),
	}
	return &ServiceContext{
		Config:    c,
		AdminAuth: middleware.NewAdminAuthMiddleware().Handle,
	}
}
