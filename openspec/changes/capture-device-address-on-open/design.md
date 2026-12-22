# Design

## Context

ConnMapHandler.OnOpen 已维护地址到连接的映射。PacketHandler.OnOpen 为空且没有继续管道。当前注册和关闭分别读取 RemoteAddr，连接上下文仅存 ID。

## Goals / Non-Goals

**Goals:** 建连时确定每条连接的地址，注册与关闭复用该地址。

**Non-Goals:** 保留按 ID 查询和 NetServer.Send 下发。TCP 协议、RPC、POST /v1/device/send 路由、鉴权及字段保持兼容。数据库表、字段、索引无变化。

## Decisions

- OnOpen 用 c.SetContext 保存当前连接的远端地址和初始为空的设备 ID，并调用 ctx.Next()。使用完整 RemoteAddr().String() 与连接池一致。每次事件都会创建新的 ConnContext，故跨事件状态保存在 gnet 连接上。
- OnTraffic 根据 ID 是否为空判断注册状态。注册校验和应答成功后在锁内补齐 ID 并写入既有 ID 到地址的索引。保持 WithAddress 读锁范围，不额外维护地址到连接的表。
- OnClose 仅在 ID 非空且索引仍匹配保存的地址时解绑，继续执行管道。已有连接池负责地址复用隔离。

## Risks / Trade-offs

若用单独 IP 识别设备，共享出口的连接会互相覆盖。保留端口并测试同 IP 不同端口。已有直接调用 accept 的测试需要先模拟建连。
