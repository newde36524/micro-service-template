# Design

## Context

ConnMapHandler 已按 RemoteAddr().String() 管理连接。session.Registry 仍按设备 ID 存储连接并直接调用 AsyncWrite，重复承担发送职责。

## Goals / Non-Goals

**Goals:** 设备表只维护 ID 与远端地址的关联，统一通过 NetServer.Send 提交下行命令。

**Non-Goals:** 不改 TCP 帧、心跳、模拟客户端、RPC 契约或 HTTP POST /v1/device/send 的路由、鉴权、请求及响应字段。数据库表、字段和索引无变化，无需迁移。

## Decisions

- 将设备表收敛为 PacketHandler 内部受锁保护的 map[string]string，ServiceContext 保存同一个 Handler 供 RPC 查询，移除独立的 session.Registry。连接上下文保留 ID 便于解绑。
- 注册时加写锁检查重复 ID，在当前事件循环写入应答成功后发布地址。心跳仍在原连接应答，避免异步引用接收缓冲区。
- SendDataLogic 完成校验和编码，通过 WithAddress(id, fn) 在读锁内调用 svcCtx.NetServer.Send(addr, frame)。未绑定或 ErrConnNotFound 返回 NotFound，其他提交错误返回 Internal。保持异步受理语义。
- ConnMapHandler 关闭时先让下游解绑，再按连接实例 CompareAndDelete。打开时用 LoadOrStore 防止覆盖尚未清理的地址，冲突连接关闭且不进入业务注册。未获地址的连接不得清理原连接资源。这样查址和提交之间地址不会被替换。

## Risks / Trade-offs

读锁只覆盖查址与提交，不等待网络回执。地址清理窗口内冲突的连接需重连，测试覆盖相同地址复用、旧关闭事件与并发提交。
