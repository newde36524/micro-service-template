package svc

import (
	"micro-service-template/apps/job/internal/config"

	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
)

func newAsynqServer(c config.Config) *asynq.Server {
	cr := c.Cache[0].RedisConf
	return asynq.NewServer(
		asynq.RedisClientOpt{Addr: cr.Host, Password: cr.Pass},
		asynq.Config{
			IsFailure: func(err error) bool {
				logx.Errorf("asynq server exec task ======== >>>>>>>>>>>  err : %+v \n", err)
				return true
			},
			Concurrency: 20, // max concurrent process job task num
		},
	)
}
