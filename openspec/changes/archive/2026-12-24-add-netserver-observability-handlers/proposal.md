## Why

现有在线数和收包数无法解释 listener 在负载下的延迟和异常。需要在保留现有协议处理和调度行为的前提下，区分资源压力、处理耗时和异常事件。

## What Changes

- 新增可单独注册的 ErrorHandler、DurationHandler 和 TraceHandler，分别负责事件分类、流量耗时和事件级追踪。
- 沿用 Prometheus 进程 CPU 和常驻内存指标，给出查询方式。利用耗时直方图计算平均值、P95、P99，另记精确最大值。
- listener 仅在注册处追加处理器。保留原有在线数、完整帧数和注册顺序，不修改 pipeline 或上下文字段。

## Capabilities

### New Capabilities

- 无。

### Modified Capabilities

- `tcp-metrics` 增加独立观测处理器的行为、边界及兼容性要求。

## Impact

涉及 common/netserver、apps/listener/internal/svc 的注册代码和相关测试。复用已有 Prometheus 和 OpenTelemetry 依赖。无协议、数据库或部署配置变更。本次仅提供查询示例，暂不调整 Grafana 面板。
