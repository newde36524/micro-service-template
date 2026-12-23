# Proposal

## Why

listener 当前没有暴露 TCP 连接规模和上行处理量。现有 Prometheus 仅抓取两个 HTTP 项目，Grafana 无法直接查看设备连接和心跳流量变化。

## What Changes

- 实现 QPSHandler、OnlineHandler、RecvPackHandler，接入现有事件管道。
- 暴露 Prometheus 指标并随本地监控栈自动加载 Grafana 仪表盘。

## Capabilities

### New Capabilities

- `tcp-metrics`: 监控 TCP 在线连接数、上行收包总量及 QPS。

### Modified Capabilities

无。

## Impact

涉及 common/netserver、apps/listener、Go 依赖声明和 deploy/docker-compose 下的监控配置。保留设备协议和现有业务接口。
