# Spec Delta

## ADDED Requirements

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
