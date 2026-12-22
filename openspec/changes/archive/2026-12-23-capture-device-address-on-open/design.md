# Design

## Context

连接池与时间轮使用远端地址。设备表在回调前释放读锁，且应答写入前即发布设备，导致地址复用误发风险和应答失败残留。

## Goals / Non-Goals

**Goals:** 在服务实例内按连接唯一编号发送，保留锁外提交。

**Non-Goals:** 不跨实例持久化编号。TCP、RPC、POST /v1/device/send 路由、鉴权、字段与数据库表、字段、索引均不变。

## Decisions

- EventEngine 的 atomic.Uint64 在 OnOpen 自增。连接上下文保存编号和业务状态，跨事件读取。编号为零表示未绑定。连接池、Send、Close 及时间轮使用同一编号。
- PacketHandler 锁内以零值预留设备 ID，锁外写应答，失败撤销，成功发布编号。按编号匹配解绑。RPC 查到编号后释放读锁再调用 Send。
- 所有仓库内调用方同步迁移，不提供按地址发送的回退路径。

## Risks / Trade-offs

旧编号只在本实例内使用，断开后失效。测试地址复用、过期关闭、重复注册及应答失败，避免串发与误删。
