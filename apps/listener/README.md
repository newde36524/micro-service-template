# Listener TCP 服务

`listener` 基于 `gnet` 构建事件驱动的 TCP 服务。通用连接管理由 [netserver](../../common/netserver/README.md) 提供，设备协议解析、注册和心跳应答由 [PacketHandler](internal/handler/packet.go) 处理。服务端还通过 [SendData RPC](internal/logic/listener/senddatalogic.go) 向在线设备下发数据。

## 设备协议与依赖

按[本地开发环境](../../docs/development/local-dev.md#按需启动)启动 Kafka 和 ZooKeeper，等待 `listener-topic` 就绪。要验证消费和打印，请同时启动 Redis、sys 和 [iot](../iot/README.md)。仅检查 TCP 应答无法判断消息是否已写入 Kafka。

[帧定义](internal/protocol/frame.go) 使用 6 字节头。正文长度与功能码各占 2 字节，均为大端序，随后是 1 字节保留标志和 1 字节方向。标志为 0，上行为 0，下行为 1。

| 功能码 | 方向与条件 | 正文 |
| --- | --- | --- |
| `0x0001` | 首帧注册，上行成功后下行应答 | 设备 ID |
| `0x0002` | 注册后上行心跳，服务端下行应答 | 空 |
| `0x0003` | 仅服务端下发 | 1 至 4096 字节的 UTF-8 文本 |

[消息契约](../../docs/development/kafka.md#消息契约)说明注册消息在 Kafka 中的格式。设备下发可通过 [client HTTP 示例](../client/readme.md#向在线设备下发文本)验证。

## 中间件如何执行

`netserver` 为每类事件维护一条独立的处理链。中间件可以实现一个或多个[事件接口](../../common/netserver/handler.go)。事件触发时，只有实现了对应接口的中间件才会按注册顺序执行。

| 事件接口       | 方法签名                               | 触发时机                       |
| -------------- | -------------------------------------- | ------------------------------ |
| `OnBoot`     | `OnBoot(*netserver.BaseContext)`     | 服务启动                       |
| `OnOpen`     | `OnOpen(*netserver.ConnContext)`     | 客户端建立连接                 |
| `OnTraffic`  | `OnTraffic(*netserver.ConnContext)`  | 收到上行数据，可能是半帧或多帧 |
| `OnClose`    | `OnClose(*netserver.ConnContext)`    | 客户端或服务端关闭连接         |
| `OnTick`     | `OnTick(*netserver.BaseContext)`     | 周期性触发，默认间隔为 2 秒    |
| `OnShutdown` | `OnShutdown(*netserver.BaseContext)` | 服务停止                       |

[事件引擎](../../common/netserver/engine.go) 默认依次注册异常恢复、连接管理和空闲超时检测三个中间件。Listener 在 [NewServiceContext](internal/svc/servicecontext.go) 中追加指标、追踪、设备协议和 Kafka 处理器。注册成功后，以绑定的设备 ID 为 key，推送原始注册帧 JSON，由 [iot](../iot/README.md) 消费。心跳照常应答、刷新空闲计时并计入收包指标，跳过 JSON 序列化和队列投递。入队返回错误时关闭连接。TCP 应答不保证 Kafka 已收到消息，详见 [Kafka 推送](../../common/netserver/README.md#kafka-推送)。

```go
packets := handler.NewPacketHandler()
kafkaHandler := netserver.NewKafkaHandler(c.KqPusher.Addrs, c.KqPusher.Topic)
server := netserver.New(c.NetServer).Regist(tcpMetrics()...).Regist(packets, kafkaHandler)
```

以 `OnTraffic` 为例，异常恢复处理器先设置 panic 恢复逻辑，超时处理器刷新空闲计时，收包指标处理器调用 `ctx.Next()` 交给 `PacketHandler` 拆帧。拆帧结束后，指标处理器再统计本次收到的完整帧数。在线连接数处理器只处理建连和断开事件，因此不参与这条链。

## 添加自定义中间件

每个中间件只负责一项工作，按需实现事件接口。例如，要记录客户端建连信息，可以在 `internal/handler` 中新增以下处理器。

```go
package handler

import (
	"micro-service-template/common/netserver"

	"github.com/zeromicro/go-zero/core/logx"
)

// OpenLogger 记录新连接的编号和客户端地址。
type OpenLogger struct{}

// OnOpen 读取建连时保存的地址，记录日志后继续执行后续处理器。
func (OpenLogger) OnOpen(ctx *netserver.ConnContext) {
	logx.Infof("客户端已连接 id=%d remote=%s", ctx.State().ID(), ctx.RemoteAddr())
	ctx.Next()
}
```

在 `NewServiceContext` 中将原来的注册语句替换为以下代码，保留已有的指标和协议处理器。

```go
server := netserver.New(c.NetServer).Regist(tcpMetrics()...).Regist(handler.OpenLogger{}, packets, kafkaHandler)
```

- 调用 `ctx.Next()` 将当前事件交给下一个处理器。调用返回后，可以继续执行统计等收尾逻辑。
- 不调用 `ctx.Next()` 就返回会跳过后续处理器，这个操作本身不会关闭连接。
- 在 `OnOpen` 或 `OnTraffic` 中需要断开连接时，调用 `ctx.Terminate()` 后返回，由事件循环关闭连接。

## 使用测试客户端

[tcpclient](cmd/tcpclient/main.go) 模拟一台设备，自动注册、发送心跳并打印服务端下发的文本。以下命令均在仓库根目录执行。

在第一个终端启动 Listener。若服务已运行，直接启动客户端即可。

```sh
go run ./apps/listener -f apps/listener/etc/listener.yaml
```

在第二个终端启动测试客户端。

```sh
go run ./apps/listener/cmd/tcpclient -addr 127.0.0.1:12001 -id device_01
```

| 参数      | 默认值              | 说明                                                                                                               |
| --------- | ------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `-addr` | `127.0.0.1:12001` | 设备连接的 TCP 地址，端口对应[服务配置](etc/listener.yaml)中的 `NetServer.ListenOn`。默认的 `18081` 是 RPC 端口 |
| `-id`   | `zsk999`          | 设备 ID，区分大小写，长度为 1～64 个字符，仅允许英文字母、数字、下划线和短横线                                     |

看到 `[注册]` 表示服务端已确认设备 ID。随后客户端每 3 秒发送一次心跳。若通过 `SendData` 向 `device_01` 发送文本 `ON`，客户端会打印最后一行。以下示例省略了时间戳。

```text
[连接] 127.0.0.1:12001
[注册] device_01 注册成功
[心跳] 收到应答
[下发] "ON"
```

- **多设备联调**：在其他终端分别启动客户端，使用不同的 `-id`。同一 ID 已在线时，服务端会拒绝新连接，原连接保持在线。
- **断线重连**：连接失败或断开后，客户端等待 3 秒再连接并重新注册。异常断网后，若服务端尚未清理旧连接，同一 ID 的重连可能暂时被拒绝。
- **退出**：按 `Ctrl+C` 停止客户端和自动重连。

## Grafana 监控看板

打开 [Listener TCP 看板](http://127.0.0.1:3000/d/listener-tcp) 查看在线连接、收包 QPS、自然周期收包统计、进程资源、上行处理耗时和异常趋势。

![Listener TCP Grafana 看板，展示在线连接、收包 QPS、资源占用和上行处理耗时](../../img/tcp_grafana_dashboards.png)

首次使用时，在仓库根目录运行 `make docker_grafana` 启动本地监控组件，并按[使用测试客户端](#使用测试客户端)中的说明启动 listener。Prometheus 每 15 秒抓取一次 [listener 指标](http://127.0.0.1:6063/metrics)。若看板显示「抓取失败」，先确认 listener 已启动且指标地址可访问。

压测时可对照客户端汇总查看以下指标。

- **在线连接与收包**：服务端在线数包含待注册连接，收包 QPS 包含注册帧和心跳帧。
- **资源占用**：CPU 以一个逻辑核为 100%，RSS 表示进程常驻内存。
- **上行耗时**：平均值、P95 和 P99 按最近一分钟的上行事件统计。最长耗时是进程启动以来的峰值，重启后重置。
- **异常与终止**：Panic、带错误关闭和主动终止分别计数。带错误关闭包含 EOF，客户端集中退出时也可能增加。

## 多设备长连接压测

在仓库根目录执行以下命令。先启动本地 listener，再运行客户端。每次成功注册（包括重连注册）都会投递消息，持续心跳不会增加 Kafka 消息数。建议先用[小规模压测](cmd/tcpclient/readme.md#小规模压测)核对负载，再扩大并发，同时观察[消费积压](../../docs/development/kafka.md#排查消息链路)和 sys 标准输出量。

```sh
go run ./apps/listener/cmd/tcpclient -addr 127.0.0.1:12001 -id load -load -clients 1000 -rate 100 -heartbeat 3s -duration 5m
```

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-load` | 关闭 | 开启压测，关闭时仍按单设备调试 |
| `-clients` | 1 | 目标设备数，必须为正整数 |
| `-rate` | 100 | 每秒拨号次数上限，正整数，首次和重连共享 |
| `-heartbeat` | 3s | 每台设备的心跳间隔，大于零且小于 1 分钟 |
| `-duration` | 0 | 总运行时间包含建连，零表示持续到中断 |

后四项仅在开启 `-load` 时可用。示例生成 `load_1` 至 `load_1000`，含后缀的 ID 最长为 64 字节。多个客户端进程应使用不同的 `-id` 前缀。大规模运行前检查客户端文件描述符上限（`ulimit -n`）和可用本地端口。

无失败时建连至少约需 10 秒，全部在线后理论心跳速率约为 333 次/秒。每台设备只允许一条待确认心跳，等待期间跳过发送。10 秒内未收到应答则断开。拨号、注册或会话失败后等待 3 秒，以原 ID 重新排队。

每秒打印汇总。按 `Ctrl+C` 或到期时关闭连接并打印一次最终汇总。

- 在线数仅含已确认注册的设备，最终值保留结束前的快照。注册成功数包含重复上线。服务端在线数还包含待注册连接。
- 心跳发送和应答 QPS 按实际采样间隔计算，最终汇总按全程计算。服务端收包数还包含注册帧。下发文本单独计数，不逐条打印。
- 平均和最大 RTT 从心跳开始写入算到完整应答到达，包含网络时间，统计全程有效样本。没有样本时显示 `-`。
- 拨号、注册、会话错误分别累计。检查拨号失败时也要排查客户端资源限制。主动停止不计为异常。
