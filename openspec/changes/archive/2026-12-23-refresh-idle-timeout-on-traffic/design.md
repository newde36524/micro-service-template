# Design

## Context

原实现等待业务层标记完整帧才重置时间轮。

## Goals / Non-Goals

**Goals:** 收到上行数据就续期，保留仅存编号的时间轮。

**Non-Goals:** 不改帧格式、非法输入关闭规则、HTTP 路由或字段、RPC 和数据库表字段索引。

## Decisions

TimeoutHandler.OnTraffic 先按连接编号重置计时再继续管道。移除 ConnContext.validFrame、Refresh 和调用点。

## Risks / Trade-offs

持续收到半包也会保活，符合已确认的空闲定义。
