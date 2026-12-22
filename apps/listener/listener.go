package main

import (
	"flag"
	"fmt"

	"micro-service-template/apps/listener/internal/config"
	"micro-service-template/apps/listener/internal/server"
	"micro-service-template/apps/listener/internal/svc"
	"micro-service-template/apps/listener/listener"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/listener.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	ctx := svc.NewServiceContext(c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		listener.RegisterListenerServer(grpcServer, server.NewListenerServer(ctx))

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()

	defer ctx.NetServer.Stop() //nolint: errcheck
	go ctx.NetServer.Start()   //nolint: errcheck

	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}
