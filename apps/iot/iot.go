// Command iot 消费设备上行消息并通过 RPC 转发。
package main

import (
	"context"
	"flag"
	"log"

	"micro-service-template/apps/iot/internal/config"
	"micro-service-template/apps/iot/internal/handler"
	"micro-service-template/apps/iot/internal/svc"

	"github.com/zeromicro/go-queue/kq"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/proc"
)

// main 加载配置并由 kq 启动 go-zero 服务及 Kafka 消费组。
func main() {
	configFile := flag.String("f", "etc/iot.yaml", "IoT service configuration")
	flag.Parse()
	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	if err := c.Validate(); err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	proc.AddShutdownListener(cancel)
	q := kq.MustNewQueue(c.KqConf, handler.NewUplinkHandler(ctx, svc.NewServiceContext(c)))
	defer q.Stop()
	q.Start()
}
