#### 项目说明
当前项目存储 rpc 服务，系统核心存放在这里

#### proto文件定义和生成
- 新增的`xxx.proto`文件存放在`proto`文件夹中，并使用`make api`命令来生成pb文件
- 新增`service`后在根目录的`sys.go`中注册新的服务，例如

```go
	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		sys.RegisterSysServer(grpcServer, sysServer.NewSysServer(ctx))
		demo.RegisterDemoRPCServer(grpcServer, demorpcServer.NewDemoRPCServer(ctx))//注册新增的服务

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
```
