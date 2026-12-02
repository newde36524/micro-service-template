// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package config

import (
	"micro-service-template/apps/job/jobtype"

	"github.com/hibiken/asynq"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/core/stores/cache"
)

type Config struct {
	service.ServiceConf
	// Redis redis.RedisConf
	Cache cache.CacheConf

	CronConf []*Cronspec `json:",optional"` // nolint:staticcheck
}

type Cronspec struct {
	Spec     string `json:"cronspec"`
	TaskType string `json:"task_type"`
}

func (c *Config) LoadCronConf() {
	c.CronConf = []*Cronspec{
		{Spec: "* * * * *", TaskType: jobtype.DemoTaskKey}, //每分钟触发一次
	}
}

func (c *Config) GetConfigs() ([]*asynq.PeriodicTaskConfig, error) {
	configs := make([]*asynq.PeriodicTaskConfig, 0, len(c.CronConf))

	for _, cfg := range c.CronConf {
		configs = append(configs, &asynq.PeriodicTaskConfig{Cronspec: cfg.Spec, Task: asynq.NewTask(cfg.TaskType, nil)})
	}
	return configs, nil
}
