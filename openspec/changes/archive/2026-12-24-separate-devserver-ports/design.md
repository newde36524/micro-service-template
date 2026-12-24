# Design

## Context

各应用均启用 DevServer 并绑定所有接口。现有 Prometheus 只抓取 client、admin 和 listener。

## Goals / Non-Goals

消除同机开发端口冲突。保留业务服务、采集范围、指标开关和 pprof 设置。

## Decisions

沿用 Prometheus 已分配的三个端口，向后连续分配 sys、job 和 scheduler。只修改四个应用各自 etc 目录内的 DevServer.Port。无 HTTP API、路由、字段、数据库表、字段或索引变更，无迁移。

## Risks / Trade-offs

运行中的应用需重启后生效。仓库外指向旧端口的自定义采集需相应调整。
