package logic

import (
	"context"
	"micro-service-template/apps/scheduler/internal/svc"

	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
)

type CronScheduler struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCronScheduler(ctx context.Context, svcCtx *svc.ServiceContext) *CronScheduler {
	return &CronScheduler{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Register 注册定时任务
func (l *CronScheduler) Register() {
	//todo register more job
	for _, cfg := range l.svcCtx.Config.CronConf {
		entryID, err := l.svcCtx.Scheduler.Register(cfg.Spec, asynq.NewTask(cfg.TaskType, nil), asynq.MaxRetry(5))
		if err != nil {
			logx.Errorf("Failed to register periodic task: cronspec=%q task=%q", cfg.Spec, cfg.TaskType)
			continue
		}
		logx.Infof("Successfully registered periodic task: cronspec=%q task=%q, entryID=%s",
			cfg.Spec, cfg.TaskType, entryID)
	}
}
