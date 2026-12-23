# Design

## Context

当前 RecvPackHandler 嵌入 ConnContext，QPSHandler 负责提交计数。

## Goals / Non-Goals

分离处理器和事件数据。HTTP、RPC、TCP 协议、数据库表字段索引及监控配置不变。

## Decisions

ConnContext 仅保留本次事件帧数。独立注册 OnlineHandler 和 RecvPackHandler，后者在下游返回时批量提交到原 Counter。保持默认注册表仅初始化一次。

## Risks / Trade-offs

收包处理器须先于拆帧处理器注册。用独立注册表验证隔离和原有指标。
