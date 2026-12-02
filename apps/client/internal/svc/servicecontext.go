// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"micro-service-template/apps/client/internal/config"
	"micro-service-template/internal"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

type ServiceContext struct {
	Config config.Config
	Redis  *redis.Redis

	*internal.Models //模型集合
}

func NewServiceContext(c config.Config) *ServiceContext {
	r := redis.MustNewRedis(c.Cache[0].RedisConf)
	return &ServiceContext{
		Config: c,
		Redis:  r,
		Models: internal.NewModels(c.Cache, c.DB),
	}
}
