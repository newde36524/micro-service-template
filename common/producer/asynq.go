package producer

import (
	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

func NewAsynqClient(redisConf redis.RedisConf) *asynq.Client {
	return asynq.NewClient(asynq.RedisClientOpt{Addr: redisConf.Host, Password: redisConf.Pass})
}
