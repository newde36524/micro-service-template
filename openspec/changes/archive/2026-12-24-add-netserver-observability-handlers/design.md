# Design

## Context

EventEngine 先注册恢复、连接管理和超时处理器。listener 使用 sync.OnceValues 共享在线和收包处理器，随后注册每个服务自己的 PacketHandler。后者对拆包、注册或应答失败记录日志并请求终止。只有 OnClose 收到引擎传入的错误。上行一次可能处理零至多帧，下行 Send 不经过上行链。

## Goals / Non-Goals

**Goals**

保持现有接口、调度和业务行为，允许独立启用每种观测能力。listener 生产代码只调整 servicecontext.go 注册区。

**Non-Goals**

不统计单帧或单个业务函数耗时，不解析日志，不追踪整条长连接或跨 RPC 传播，不改变默认引擎和既有 Handler。无 HTTP 接口、路由、请求响应字段、数据库表、字段或索引变化，无迁移。

## Decisions

### 注册与状态

在现有 online、recv 之后、packets 之前依次追加 ErrorHandler、TraceHandler、DurationHandler，保留 packets 的实例隔离。沿用注册区一次初始化机制，避免重复注册。三者均仅调用一次 Next，彼此无引用，无必需的相对顺序。计时器和 span 使用调用局部变量，采集器由各 Handler 持有。禁止修改 pipe.go、根调度逻辑、BaseContext、ConnContext 和 ConnState，不借用 Data、WithValue 或引擎保存观测状态。保留 packetCount。任何新增 ctx 字段必须先停下并单独提交用户审查。

### 异常

ErrorHandler 覆盖 OnOpen、OnTraffic、OnClose。使用三个无标签计数器，避免引入设备、连接、地址或错误文本标签。

| 指标 | 增量条件 |
| --- | --- |
| listener_tcp_panics_total | 在 defer 中捕获下游 panic，计一次并立即按原值重新抛出，保持原恢复行为 |
| listener_tcp_close_errors_total | 进入 OnClose 时 ctx.Err() 非空，包含引擎传入的 EOF |
| listener_tcp_terminations_total | OnOpen 或 OnTraffic 正常返回且 terminated 从假变真，每事件一次 |

若请求终止后又 panic，该次只记 panic。关闭是独立事件，可另计关闭错误。默认处理器在进入观测链前拦截的超时、重复关闭和异常不可见。无法仅凭终止标记区分业务拒绝和正常主动断开。

### 耗时

DurationHandler 在 OnTraffic 中围绕 Next 计时，defer 记录单调时钟差。listener_tcp_traffic_duration_seconds 直方图覆盖 10 微秒到 10 秒的分段桶和溢出桶，提供次数、总秒数和分位估算。listener_tcp_traffic_duration_max_seconds 通过原子比较更新纳秒最大值，由 GaugeFunc 在抓取时转换成秒。初始为零，进程重启重置，不按抓取周期清空。直方图分位数无法给出精确最大值。

### 追踪

TraceHandler 只实现 OnTraffic。通过现有 OpenTelemetry provider 从 ctx.Context 开始 span，名称固定为 netserver.traffic。将派生上下文赋给原有嵌入字段，defer 结束 span，不回写旧上下文覆盖下游新增的业务值。事件上下文为每次回调新建，无跨事件复用。使用嵌入的 Context 避免将 BaseContext.Err 的连接错误当成取消信号。无父链路时从本次事件开始，无 SDK 时沿用默认行为。禁止记录原始包体，不在事件循环初始化或刷新导出器。

### 查询示例

按实例保留时间序列。CPU 单位为核，RSS 单位为字节。直方图平均值仅在窗口内有样本时解读。

```promql
rate(process_cpu_seconds_total{job="listener"}[1m])
process_resident_memory_bytes{job="listener"}
listener_tcp_traffic_duration_max_seconds{job="listener"}
rate(listener_tcp_traffic_duration_seconds_sum{job="listener"}[1m]) / rate(listener_tcp_traffic_duration_seconds_count{job="listener"}[1m])
histogram_quantile(0.95, rate(listener_tcp_traffic_duration_seconds_bucket{job="listener"}[1m]))
histogram_quantile(0.99, rate(listener_tcp_traffic_duration_seconds_bucket{job="listener"}[1m]))
```

## Risks / Trade-offs

- 历史峰值不会回落，近期慢请求看窗口分位数。事件吞吐可直接从直方图次数求速率。其他候选项包括 Go 堆、GC、goroutine 数，先核对现有采集器。建连速率、断连速率和处理中事件数留待后续按需增加。
- 追踪采样和直方图会增加热路径成本。用内存基准对比启用前后分配和耗时，按需移除对应注册即可回退。未配置导出时只能验证上下文传播，无法在后端查看链路。
