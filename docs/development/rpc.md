# RPC

| 服务 | 源定义 | 入口 | 默认端口 |
| --- | --- | --- | --- |
| Sys、DemoRPC | [sys.proto](../../apps/sys/proto/sys.proto)、[demo.proto](../../apps/sys/proto/demo.proto) | [sys.go](../../apps/sys/sys.go) | 18080 |
| Listener | [listener.proto](../../apps/listener/proto/listener.proto) | [listener.go](../../apps/listener/listener.go) | 18081 |

## 修改接口

1. 修改所属应用的 `proto/` 源定义，保留已有 protobuf 字段编号和 gRPC 服务路径，除非需求明确要求调整。sys 的 `go_package` 为 `micro-service-template/apps/sys/pb/<包名>`，listener 使用 `micro-service-template/apps/listener/pb`。
2. 准备 protoc、goctl、protoc-gen-go 和 protoc-gen-go-grpc。在根目录运行对应的生成命令。[sys Makefile](../../apps/sys/Makefile) 与 [listener Makefile](../../apps/listener/Makefile) 都遍历各自的 proto 文件，执行 `goctl rpc protoc` 并传入 `--multiple`。
3. 检查 `pb/`、`client/`、`internal/server/` 和 `internal/logic/` 的差异。server 负责适配，业务逻辑放在 logic。新增 service 时，在应用入口的 gRPC 初始化回调中注册对应的 `Register…Server`。
4. 调用方在自己的 ServiceContext 中初始化 zrpc 客户端，使用服务提供方生成的封装，传递当前上下文。跨 service 调用即使在同一个 sys 进程内也走网络 gRPC，不直接调用其他服务的 logic 或 server。

```sh
# 按变更范围选择对应命令
make -C apps/sys api
make -C apps/listener api
```

## 调用与验证

本地使用 Target 直连。例如 [iot](../../apps/iot/internal/svc/servicecontext.go) 使用 `SysRPC.Target`，client 使用 `ListenerRPC.Target` 下发设备消息。启用 etcd 时服务端和调用方使用相同的注册键。

修改 Sys 服务后检查 iot、client、admin 和 job，修改 Listener 服务后检查 client。对改动的服务及实际调用方执行 [Go 验证](go.md#验证)。
