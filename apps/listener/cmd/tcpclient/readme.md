# TCP 设备测试客户端

先按 [listener 说明](../../README.md#使用测试客户端)启动服务。下列命令均在仓库根目录执行。

## 单设备

```sh
go run ./apps/listener/cmd/tcpclient -addr 127.0.0.1:12001 -id device_01
```

客户端自动注册，每 3 秒发送心跳，打印下发文本。保持连接时可以从 [client](../../../client/readme.md#向在线设备下发文本) 发起下发。按 Ctrl+C 停止并退出自动重连。

## 小规模压测

```sh
go run ./apps/listener/cmd/tcpclient -load -id demo -clients 10 -rate 5 -heartbeat 3s -duration 30s
```

示例使用 `demo_1` 至 `demo_10`。`-clients`、`-rate`、`-heartbeat` 和 `-duration` 仅在 `-load` 模式可用。注册会产生 Kafka 消息，心跳仅用于 TCP 保活。扩大规模前检查[资源与统计口径](../../README.md#多设备长连接压测)。
