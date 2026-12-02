package demo

import (
	"context"
	"micro-service-template/apps/job/internal/svc"

	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/logx"
)

type DemoTaskProcesser struct {
	svcCtx *svc.ServiceContext
}

func NewDemoTaskProcesser(svcCtx *svc.ServiceContext) *DemoTaskProcesser {
	return &DemoTaskProcesser{svcCtx: svcCtx}
}

func (p *DemoTaskProcesser) ProcessTask(ctx context.Context, task *asynq.Task) error {
	//todo anything you want to do
	logx.Infof("demo task exec success, task type: %s, payload: %s", task.Type(), string(task.Payload()))
	return nil
}
