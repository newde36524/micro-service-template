package logic

import (
	"context"
	"micro-service-template/apps/job/internal/logic/demo"
	"micro-service-template/apps/job/internal/svc"
	"micro-service-template/apps/job/jobtype"

	"github.com/hibiken/asynq"
)

type CronJob struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCronJob(ctx context.Context, svcCtx *svc.ServiceContext) *CronJob {
	return &CronJob{
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// register job
func (l *CronJob) Register() *asynq.ServeMux {
	mux := asynq.NewServeMux()
	//注册异步任务
	mux.Handle(jobtype.DemoTaskKey, demo.NewDemoTaskProcesser(l.svcCtx))
	//todo register more job
	return mux
}
