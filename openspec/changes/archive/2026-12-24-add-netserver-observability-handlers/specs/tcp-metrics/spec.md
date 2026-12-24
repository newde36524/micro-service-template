# Spec Delta

## ADDED Requirements

### Requirement: 独立注册与兼容性
新增观测能力 SHALL 通过独立 Handler 实现，各自维护状态，不依赖其他 Handler 或其私有数据。不得修改 pipeline、扩展上下文字段或通过上下文传递指标状态。保留 packetCount 的完整帧语义。

#### Scenario: 独立使用与组合
- **WHEN** 分别单独注册、组合或调换三个观测 Handler 在业务处理器之前的顺序
- **THEN** 各自能独立工作，业务仅执行一次，在线数、拆帧、应答和关闭行为保持原样

#### Scenario: 多次初始化
- **WHEN** 同进程重复创建 listener 服务上下文
- **THEN** 不重复注册指标，每次事件仅由该服务对应的链处理一次

### Requirement: 事件分类
ErrorHandler SHALL 分别统计穿过其调用边界的 panic、带错误的关闭通知和下游主动终止，不从日志推断错误，不把三项相加作为业务失败数。

#### Scenario: 异常传播
- **WHEN** 下游发生 panic
- **THEN** panic 增加一次，原值继续传播，外层恢复产生的终止不计为主动终止

#### Scenario: 主动终止和关闭
- **WHEN** 下游在一次流量事件中多次请求终止并正常返回，之后收到带错误的关闭通知
- **THEN** 主动终止和带错误关闭各增加一次，正常无错误关闭不增加错误计数

### Requirement: 上行事件耗时
DurationHandler SHALL 按每次进入的 OnTraffic 调用记录下游耗时秒数，提供直方图和自本进程首次注册以来的并发安全最大值。

#### Scenario: 分片与多帧
- **WHEN** 两次回调分别收到半帧和补齐后的三帧，耗时分别为 8 毫秒和 2 毫秒
- **THEN** 耗时样本增加两次，完整帧增加三次，初始为零的最大值变为 0.008 秒

#### Scenario: 并发与异常退出
- **WHEN** 并发回调分别正常结束、提前终止或发生 panic
- **THEN** 每次均记录一个样本，最大值不会被较小值覆盖，原有退出行为不变

### Requirement: 事件链路追踪
TraceHandler SHALL 使用现有 BaseContext.Context 为每次上行事件创建并结束 span，保留父链路和业务上下文语义。

#### Scenario: 下游读取链路
- **WHEN** 已配置追踪提供者且调用上下文含父 span
- **THEN** 下游可从现有上下文读取同一 trace 下的事件 span，正常、终止及 panic 路径均结束该 span

#### Scenario: 未配置导出
- **WHEN** 未配置追踪提供者或未采样
- **THEN** 业务照常执行，无需 listener 增加配置或初始化导出器

### Requirement: 进程资源复用
系统 SHALL 复用 Prometheus 进程 CPU 时间和常驻内存指标，不在 TCP 事件中采样资源或重复注册采集器。

#### Scenario: 进程资源查询
- **WHEN** 已采集足够的进程样本
- **THEN** 可按实例查询 CPU 平均使用核数和常驻内存字节数，缺失样本不补零
