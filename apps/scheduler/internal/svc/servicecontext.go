// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package svc

import (
	"micro-service-template/apps/scheduler/internal/config"

	"github.com/hibiken/asynq"
)

type ServiceContext struct {
	Config    config.Config
	Scheduler *asynq.Scheduler
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:    c,
		Scheduler: newScheduler(c),
	}
}
