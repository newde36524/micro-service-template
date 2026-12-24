# tcp-metrics Specification

## Purpose

为设备接入服务提供可观测的在线连接数、收包累计值和每秒收包速率，让开发人员在 Grafana 核对设备上下线及心跳负载，并能识别监控采集异常。

## Requirements

### Requirement: 在线连接
系统 SHALL 用 listener_tcp_connections 表示当前已建立且未关闭的 TCP 连接数，包含待注册连接。

#### Scenario: 连接生命周期
- **WHEN** 两条连接建立，其中一条注册，另一条超时关闭并重复通知关闭
- **THEN** 在线数依次从 0 到 2，注册不改变计数，关闭后保持 1

### Requirement: 上行计数
系统 SHALL 对每个按协议拆出的完整上行帧累计 listener_tcp_packets_received_total。计数从零开始，不含下行数据和应答。

#### Scenario: 分片与粘包
- **WHEN** 注册帧分段到达，后半段与两个心跳一起到达且均处理成功
- **THEN** 首段不计数，补齐后收包计数增加 3

#### Scenario: 处理失败
- **WHEN** 已拆出的完整注册帧因 ID 冲突或写应答失败被拒绝
- **THEN** 收包数增加 1，仅凭非法包头就关闭的连接不额外计包

### Requirement: 指标展示
系统 SHALL 暴露 GET /metrics 并在 Grafana 自动加载在线数、累计收包数和收包 QPS 面板，指标不得以设备 ID、地址或连接编号为标签。

#### Scenario: 持续采集
- **WHEN** Prometheus 已采集到足够样本
- **THEN** Grafana 可显示最近一分钟平均每秒收包数、当前连接及进程累计收包数，进程重启后速率不出现负值

#### Scenario: 抓取失败
- **WHEN** listener 停止且抓取失败
- **THEN** 仪表盘显示采集不可用，便于区分正常零流量

### Requirement: 自然周期收包统计
仪表盘 SHALL 按上海时间显示所选周期的收包增量和历史柱状图，支持 N 分钟、小时、天和自然月，保留进程累计及 QPS。

#### Scenario: 整点与分钟边界
- **WHEN** 14:37 选择每小时或每 5 分钟
- **THEN** 本期分别从 14:00 或 14:35 开始，历史周期互不重叠

#### Scenario: 日历边界
- **WHEN** 上海时间跨越午夜、月初、闰年二月或年初
- **THEN** 按当地日期和真实月长分段，本期只包含边界后的已采集数据

#### Scenario: 计数器重置
- **WHEN** listener 在同一周期内重启
- **THEN** 统计不出现负增量，缺失历史不伪造完整值

### Requirement: 本地历史保留
Prometheus SHALL 使用 90 天保留期并复用原数据卷。

#### Scenario: 配置更新
- **WHEN** 更新已有监控栈
- **THEN** 运行参数显示 90 天，已有历史仍可查询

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

### Requirement: Listener 运行概览与趋势
Grafana SHALL 保留原有采集状态、连接、收包、自然周期和历史统计，使用现有 listener 指标展示资源、上行事件耗时与异常。

#### Scenario: 有效采样
- **WHEN** 选定时段有足够样本
- **THEN** 展示单核口径 CPU、RSS、Go 堆、Goroutine、GC 暂停、平均与 P95、P99 上行耗时及进程历史峰值

#### Scenario: 异常分类
- **WHEN** 查看异常统计
- **THEN** 分别展示 panic、带错误关闭和主动终止的累计值与速率，注明关闭包含 EOF，不合计为业务错误

#### Scenario: 采集缺失
- **WHEN** 目标离线或缺少样本
- **THEN** 保留原有采集状态提示，新增查询不把缺失值补为零
