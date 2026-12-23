# Design

## Context

现有面板按进程显示累计 Counter，Prometheus 采集间隔为 15 秒。

## Goals / Non-Goals

按上海时区展示自然周期增量。保留原指标、HTTP 路由、字段和数据库表字段索引，无业务代码或数据库迁移。

## Decisions

使用 Grafana 变量选择周期。由 PromQL 按各实例的相邻采样增量处理重置后再按日历分组。用周期开始时间标识各柱，本期截至查询结束时间。仅变更 Prometheus 启动参数，延用原配置和数据卷。

## Risks / Trade-offs

采样统计存在边界误差，无法恢复已过期数据。延长保留期会增加所有抓取任务的磁盘占用。验证查询开销与重启前后的数据连续性。
