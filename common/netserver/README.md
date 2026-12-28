# netserver 内置 Handler

在 `Start()` 前用 `Regist` 注册处理器。[事件引擎](engine.go) 为每种事件创建独立的上下文，按注册顺序调用实现了对应接口的 Handler。调用一次 `ctx.Next()` 会同步执行后续处理器，返回后可以统计耗时或收包数。直接返回会截断当前事件链。要在建连或收包后关闭连接，调用 `ctx.Terminate()`。

## 默认处理器

[NewEventEngine](engine.go) 按以下顺序自动安装三个[处理器](handler.go)，无需手动注册。

| Handler | 行为 |
| --- | --- |
| `RecoverHandler` | 捕获下游 panic 并记录堆栈。建连或收包时发生 panic 会关闭连接。 |
| `ConnMapHandler` | 建连时分配实例内唯一的 `ctx.State().ID()`，供 `Send` 和 `Close` 使用。断开时移除编号。 |
| `TimeoutHandler` | 建连和每次上行事件刷新 1 分钟空闲计时，半包也会续期。停机时停止时间轮。 |

## 可选处理器

将观测处理器放在业务处理器前，才能覆盖业务执行过程。下面的函数适用于每个 Prometheus 默认注册表只初始化一次的场景。

```go
package example

import "micro-service-template/common/netserver"

func NewServer(cfg netserver.NetConfig, packets netserver.OnTraffic) netserver.NetServer {
	return netserver.New(cfg).Regist(
		netserver.NewOnlineMetricsHandler(),
		netserver.NewRecvPackMetricsHandler(),
		netserver.NewErrorMetricsHandler(),
		netserver.NewTraceHandler(),
		netserver.NewDurationMetricsHandler(),
		packets,
	)
}
```

| 构造函数 | 事件 | 观测内容 |
| --- | --- | --- |
| [NewOnlineMetricsHandler](metrics.go) | Open、Close | `listener_tcp_connections` 包含尚未注册的 TCP 连接。 |
| [NewRecvPackMetricsHandler](metrics.go) | Traffic | `listener_tcp_packets_received_total` 按 `TryRead(n, true)` 成功消费的完整帧计数。半包不计，一次事件可计多帧。 |
| [NewErrorMetricsHandler](error_handler.go) | Open、Traffic、Close | `listener_tcp_panics_total` 统计下游 panic 并重抛。`listener_tcp_close_errors_total` 统计带错误的关闭。`listener_tcp_terminations_total` 统计建连或收包正常返回时新增的主动终止。 |
| [NewTraceHandler](trace_handler.go) | Traffic | 每次事件创建一个 `netserver.traffic` span，通过 `ctx.Context` 传给下游。应用负责配置 OpenTelemetry 导出。 |
| [NewDurationMetricsHandler](duration_handler.go) | Traffic | `listener_tcp_traffic_duration_seconds` 记录下游耗时分布，`listener_tcp_traffic_duration_max_seconds` 记录注册以来的峰值，单位均为秒。 |
| [NewKafkaHandler](handler.go) | Boot、Shutdown | 创建指定 topic 的生产者，启动时为当前引擎安装推送函数，停机时关闭生产者。 |

指标构造函数会立即注册指标，同一注册表重复构造会 panic。多个服务共用注册表时，可用 `sync.OnceValue` 复用实例，指标将汇总多个服务的数据。

## Kafka 推送

为每个引擎创建一个 `KafkaHandler`。调用 `netserver.NewKafkaHandler(addrs, topic, opts...)` 时，传入 Kafka broker 地址列表、目标 topic 和可选的 `kq.PushOption`。

```go
kafkaHandler := netserver.NewKafkaHandler([]string{"localhost:9092"}, "tcp-events")
server := netserver.New(cfg).Regist(kafkaHandler, packets)
```

示例中的 `cfg` 为 `NetConfig`，`packets` 为业务处理器。请确保目标主题存在。

启动时，KafkaHandler 为引擎安装推送函数并调用 `ctx.Next()`。需要在启动或停机回调中推送的处理器应注册在它之后。收包回调可直接调用 [ctx.PushQueue(key, val)](context.go)，无需按连接初始化。停机时先执行下游回调，再等待在途调用结束并关闭生产者。推送函数执行期间持有引擎的队列读锁，回调中不要重入同一引擎的队列方法。未配置或已卸载时返回 `netserver.ErrQueuePusherNotFound`。

推送函数绑定的是 `kq.Pusher.KPush`。默认异步批量发送，返回 nil 只表示本地接收，后续写入失败由依赖记录日志。默认按分区负载分配消息，传入 key 也不保证相同 key 的消息落在同一分区。`kq.WithSyncPush()` 会等待写入返回，在收包回调中使用会阻塞事件循环。
