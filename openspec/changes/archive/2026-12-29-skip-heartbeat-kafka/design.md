## Context
当前 readAndAccept 在 accept 成功后对所有帧调用 PushQueue。

## Goals / Non-Goals
心跳仅在 TCP 层处理。注册的主题、设备 ID 键、Packet JSON、错误处理保持不变。HTTP 接口、路由、字段、数据库表、字段和索引均不变，无迁移。

## Decisions
在 accept 成功后判断 protocol.Heartbeat，直接返回已消费的完整帧并继续拆包。过滤发生在 JSON 序列化之前，不修改通用 netserver 和下游消费逻辑。

## Risks / Trade-offs
历史心跳仍可被消费。下游不能再据新心跳消息判断在线状态。
