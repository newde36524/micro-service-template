package main

import (
	"flag"
	"fmt"

	"micro-service-template/apps/sys/internal/config"
	demorpcServer "micro-service-template/apps/sys/internal/server/demorpc"
	sysServer "micro-service-template/apps/sys/internal/server/sys"
	"micro-service-template/apps/sys/internal/svc"
	"micro-service-template/apps/sys/pb/demo"
	"micro-service-template/apps/sys/pb/sys"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/sys.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		sys.RegisterSysServer(grpcServer, sysServer.NewSysServer(ctx))
		demo.RegisterDemoRPCServer(grpcServer, demorpcServer.NewDemoRPCServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
