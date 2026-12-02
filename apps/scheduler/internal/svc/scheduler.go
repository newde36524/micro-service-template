package svc

import (
	"micro-service-template/apps/scheduler/internal/config"
	"time"

	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
)

// create scheduler
func newScheduler(c config.Config) *asynq.Scheduler {
	redisConf := c.Cache[0].RedisConf
	// location, _ := time.LoadLocation("Asia/Shanghai")
	return asynq.NewScheduler(
		asynq.RedisClientOpt{
			Addr:     redisConf.Host,
			Password: redisConf.Pass,
		}, &asynq.SchedulerOpts{
			Location: time.Local,
			PostEnqueueFunc: func(info *asynq.TaskInfo, err error) {
				if err != nil {
					logx.Errorf("Scheduler EnqueueErrorHandler <<<<<<<===>>>>> err : %+v , task : %+v", err, info)
				}
			},
		})
}
