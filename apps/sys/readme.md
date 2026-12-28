# 内部 gRPC 服务

[sys.go](sys.go) 在一个 zrpc 服务中注册 Sys 和 DemoRPC。默认监听 18080，开发和测试模式启用 gRPC 反射。

## 启动与验证

按[本地开发环境](../../docs/development/local-dev.md)启动 Redis，检查 [sys.yaml](etc/sys.yaml) 中的 `Cache` 与 `DB.DataSource`。[ServiceContext](internal/svc/servicecontext.go) 初始化 Redis、Asynq 生产者和数据库模型。打印上行消息本身不访问业务表。

```sh
(cd apps/sys && go run .)
```

从仓库根目录启动上述命令后，可按 [client 示例](../client/readme.md#启动与验证)验证回显，或按 [IoT 联调](../iot/README.md#本地运行)验证上行输出，已启动的 sys 无需重复启动。

| RPC 路径 | 行为 |
| --- | --- |
| `/sys.DemoRPC/Ping` | [回显请求中的 ping](internal/logic/demorpc/pinglogic.go)，供 client 和 admin 使用 |
| `/sys.Sys/Ping` | [占位方法](internal/logic/sys/pinglogic.go)，返回空响应 |
| `/sys.Sys/PrintIotMessage` | [记录设备上行消息](internal/logic/sys/printiotmessagelogic.go)，使用 `fmt.Println` 打印 key 和转换为字符串的 value，返回空响应 |

在运行 sys 的终端查看 `iot uplink`。此方法直接写标准输出，不经过 logx 文件日志。输出包含设备标识和完整消息，示例见 [IoT 联调](../iot/README.md#本地运行)。

## 开发

修改 [sys.proto](proto/sys.proto) 或 [demo.proto](proto/demo.proto)，在根目录运行 `make -C apps/sys api`。新 service 需在入口注册。调用方使用 [client](client/) 下的生成封装，具体流程见 [RPC 开发规范](../../docs/development/rpc.md)。
