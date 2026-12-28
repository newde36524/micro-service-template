# IoT 上行消息消费服务

[listener](../listener/README.md) 向 `listener-topic` 投递每次成功处理的注册帧和心跳帧。iot 将 Kafka key 和 value 原样交给 [Sys.PrintIotMessage](../sys/proto/sys.proto)，sys 通过 logx 记录一行日志。key 是设备 ID，兼容历史空键。value 是上行 Packet JSON，Data 为 Base64 编码的正文，心跳正文为空。

## 本地运行

按[本地开发环境](../../docs/development/local-dev.md)启动依赖，等待 Kafka 初始化主题。在仓库根目录打开三个终端，分别运行以下命令。

```sh
(cd apps/sys && go run .)
(cd apps/iot && go run .)
(cd apps/listener && go run .)
```

使用设备客户端注册，在另一个终端查看 sys 日志。

```sh
go run ./apps/listener/cmd/tcpclient -addr 127.0.0.1:12001 -id demo
```

```sh
grep 'iot uplink' apps/sys/logs/access.log
```

每次注册的 Code 为 1，每次心跳的 Code 为 2。日志包含完整的设备标识和消息内容。

## 消费与故障恢复

[默认配置](etc/iot.yaml) 使用 Kafka `127.0.0.1:9092`、消费组 `iot`、SysRPC `127.0.0.1:18080` 和开发端口 `6067`。首次启动从最早可用消息消费，重启从组已提交的位置继续。

保持单连接、单消费者和单处理协程，关闭 ForceCommit 和 CommitInOrder。RPC 调用超时为 2 秒，失败后间隔 1 秒重试同一条消息，期间后续消息等待。停机可取消重试。消费成功后 kq 定期提交进度，打印成功但未提交时重启可能产生重复日志。TCP 应答也不代表 Kafka 已持久化消息。
