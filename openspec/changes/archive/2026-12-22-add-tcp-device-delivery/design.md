# Design

## Context

listener 同进程监听 TCP 12001 和 gRPC 18081。当前入口注册旧 listener 包，Makefile 生成 pb 与多服务适配器。client 只配置了 SysRPC。common/netserver 按远端地址发送，默认 Handler 切片未展开，超时器只在连接建立时设置。

## Goals / Non-Goals

**Goals:** 在单实例内网联调中按设备 ID 发送文本，支持分帧、续期和断线清理。

**Non-Goals:** 多实例路由、设备认证、用户绑定、离线队列、设备执行回执。

## Decisions

### 协议与连接

使用三字节固定头，长度只计正文，文本可含换行。以下为十六进制示例。

| 类型 | 方向 | 示例 |
| --- | --- | --- |
| 注册 A1 | 上行，成功原帧应答 | 01 00 02 41 31 |
| 心跳 | 上行，建议每 20 秒，原帧应答 | 02 00 00 |
| 下发 ON | 下行 | 03 00 02 4F 4E |

在 listener 的 ServiceContext 注册专用 PacketHandler。OnTraffic 预读头，校验方向、状态和长度，再循环消费完整帧，半包保留，跨回调持有的数据须复制。注册与发送规则放 internal/logic，连接表由 ServiceContext 共享。使用互斥保护 ID 到会话的映射，原子拒绝重复 ID，按会话身份删除，避免地址复用误投。向当前会话直接提交 AsyncWrite，关闭与提交同步。

展开默认 Handler 参数，按会话维护 60 秒空闲期限，仅合法完整注册或心跳刷新，旧定时回调先核对会话及最新期限。OnClose 清理定时器和绑定，继续管道。

### RPC 和 HTTP

沿用 apps/listener/proto/listener.proto 新增 SendData，入口切到 pb 和 internal/server/listener，避免同进程加载两套同名描述符。保留 Ping 路径和字段。连接由 listener 持有，client 通过 ServiceContext 中的 ListenerRPC.Target 直连本地 127.0.0.1:18081，使用生成客户端传递请求上下文，无需 sys 中转。

新增无需 JWT 的路由 POST /v1/device/send。无旧路由调整。

| HTTP 字段 | RPC 字段 | 约束 |
| --- | --- | --- |
| 请求 deviceId | string device_id = 1 | 必填，完整匹配 [A-Za-z0-9_-]{1,64} |
| 请求 data | string data = 2 | 必填，UTF-8 原文 1 至 4096 字节 |
| 响应 accepted | bool accepted = 1 | true 表示写入已受理 |

请求示例 `{"deviceId":"A1","data":"ON"}`。HTTP 与 RPC 分别校验。参数错误、离线、提交失败分别使用 InvalidArgument、NotFound、Internal，client 映射到 common/xerr 并区分 RPC 不可用，沿用 common/response。数据库表、字段、索引均无变化。

## Risks / Trade-offs

- 自报 ID 可被抢注，任何可访问接口的人都能向已知 ID 的设备下发数据。仅在受信隔离网络联调，限制三个端口访问。
- 异步提交后可能断线，超时结果未知。禁止自动重发，避免重复操作。

## Migration Plan

先部署 listener 并连接新版硬件，再配置和发布 client。旧裸流连接需升级协议。回退时先撤下 client 新入口，再回退 listener。

## TCP 客户端

apps/listener/cmd/tcpclient 使用 Go net 和 internal/protocol，-addr 默认 127.0.0.1:12001，-id 必填。注册确认后每 20 秒心跳，输出下发文本，断线等待 3 秒再连接注册。
