package svc

import (
	"micro-service-template/apps/job/internal/config"

	"github.com/hibiken/asynq"
)

//nolint:unused
func newAsynqClient(c config.Config) *asynq.Client {
	cr := c.Cache[0].RedisConf
	return asynq.NewClient(asynq.RedisClientOpt{Addr: cr.Host, Password: cr.Pass})
}
