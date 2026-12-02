// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package main

import (
	"context"
	"flag"
	"micro-service-template/apps/scheduler/internal/config"
	"micro-service-template/apps/scheduler/internal/logic"
	"micro-service-template/apps/scheduler/internal/svc"
	"os"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
)

var configFile = flag.String("f", "etc/scheduler-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	c.LoadCronConf()

	svcContext := svc.NewServiceContext(c)
	ctx := context.Background()
	mqueueScheduler := logic.NewCronScheduler(ctx, svcContext)
	mqueueScheduler.Register()

	if err := svcContext.Scheduler.Run(); err != nil {
		logx.Errorf("Kuaima SchedulerErr run err:%+v", err)
		os.Exit(1)
	}
}
