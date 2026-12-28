# IoT 上行消息消费服务

[listener](../listener/README.md) 向 `listener-topic` 投递成功注册的设备帧，心跳由 listener 本地应答。iot 将 Kafka key 和 value 原样交给 [Sys.PrintIotMessage](../sys/proto/sys.proto)，sys 将收到的键值打印到标准输出。key 是设备 ID，兼容历史空键。value 是上行 Packet JSON，Data 为 Base64 编码的正文。

## 本地运行

按[本地开发环境](../../docs/development/local-dev.md#按需启动)启动 Redis、Kafka 和 ZooKeeper，确认 `listener-topic` 已选出分区 Leader。在仓库根目录打开三个终端，分别运行以下命令。

```sh
(cd apps/sys && go run .)
(cd apps/iot && go run .)
(cd apps/listener && go run .)
```

保持三个进程运行。用设备客户端注册，等待一次心跳后查看运行 sys 的终端。

```sh
go run ./apps/listener/cmd/tcpclient -addr 127.0.0.1:12001 -id demo
```

设备 `demo` 的注册输出如下。后续心跳只在测试客户端显示应答，不会触发新的 RPC。若队列中仍有旧版 listener 投递的心跳（Code 为 2），iot 会照常转发。

```text
iot uplink demo {"BodyLen":4,"Code":1,"Flag":0,"Dst":0,"Data":"ZGVtbw=="}
```

[当前打印方法](../sys/internal/logic/sys/printiotmessagelogic.go) 使用 `fmt.Println`。即使配置了文件日志，也应在 sys 标准输出中查找 `iot uplink`。

## 消费与故障恢复

[默认配置](etc/iot.yaml) 使用 Kafka `127.0.0.1:9092`、消费组 `iot`、SysRPC `127.0.0.1:18080` 和开发端口 `6067`。首次启动从最早可用消息消费，重启从组已提交的位置继续。

保持单连接、单消费者和单处理协程，关闭 ForceCommit 和 CommitInOrder。RPC 调用超时为 2 秒，失败后间隔 1 秒重试同一条消息，期间后续消息等待。停机可取消重试。消费成功后 kq 定期提交进度，打印成功但未提交时重启可能重复打印。TCP 应答也不代表 Kafka 已持久化消息。

## 代码入口与扩展

| 入口 | 职责 |
| --- | --- |
| [iot.go](iot.go) | 加载配置，注册停机取消函数，启动 kq 消费队列 |
| [config](internal/config/config.go) | 校验并发和消费进度提交策略 |
| [svc](internal/svc/servicecontext.go) | 根据 SysRPC 配置创建共享的生成客户端 |
| [handler](internal/handler/uplink.go) | 接收 Kafka 消息，将服务生命周期与消息上下文关联 |
| [logic](internal/logic/forward.go) | 逐条转发，保留 key 和原始字节，失败时等待重试 |

扩展消息处理时，在 logic 中实现业务分支并传递消费上下文。用[内存测试](internal/handler/uplink_test.go)验证失败恢复、取消和历史空键。新增独立订阅时，先明确消费组与消息契约，参见 [Kafka 消息示例](../../docs/development/kafka.md#消息契约)和[积压排查](../../docs/development/kafka.md#排查消息链路)。
