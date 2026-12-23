# Design

## Context

listener 使用 gnet 管道。一次 OnTraffic 可能包含半帧或多帧。现有 Prometheus 每 15 秒抓取 client、admin，Grafana 已有 UID 为 prometheus 的数据源。

## Goals / Non-Goals

**Goals:** 从同一个累计计数器得到收包总量和 QPS，在线数按连接统计。

**Non-Goals:** 不改变业务 HTTP 路由及字段、TCP、RPC、时间轮和数据库表字段索引。无需迁移。暂不增加告警或设备维度。

## Decisions

- OnlineHandler 在连接池处理器之后统计 OnOpen 和 OnClose，使用 Gauge，复用连接池对重复关闭的过滤。
- RecvPackHandler 提供完整上行帧计数入口。PacketHandler 在校验帧头、方向和长度并成功 Next 后、业务处理前通知一次，累加到当前事件上下文。QPSHandler 包裹 OnTraffic，在下游返回时将这批帧数一次 Add 到共享 Counter。两个 Handler 分别负责逐帧计数和批量提交。超时处理不依赖统计。
- Prometheus 计算 QPS，Go 不增加定时器或第二份速率计数。Grafana 使用 sum(rate(listener_tcp_packets_received_total{job="listener"}[1m]))。总量和在线数分别用 sum 聚合，采集状态用 up{job="listener"}。累计量随进程重启归零。
- 复用现有 prometheus/client_golang 版本，设为直接依赖。生产按进程注册一次，测试使用独立 Registry。无设备或地址标签。指标初始化为零，不在事件循环发网络请求。
- listener 的 go-zero DevServer 提供 GET /metrics，监听 0.0.0.0:6063，返回 Prometheus 指标文本，关闭 pprof。Prometheus 新增 listener 目标 host.docker.internal:6063。Compose 只读挂载 Grafana 仪表盘配置和 JSON，复用已有数据源。更新本地说明，不改 Makefile。

## Risks / Trade-offs

一分钟速率平滑短时尖峰，需要至少两个样本。监控端口限可信网络使用。拆帧前拒绝的非法头不计数，已完整拆出的帧即使业务拒绝仍计入。
