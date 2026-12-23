# Design

## Context

PacketHandler.OnTraffic 通过 Peek 查看三字节帧头，调用 protocol.Size 校验长度，再检查 InboundBuffered 并调用 Next。现有测试连接也实现了这三个方法。

## Goals / Non-Goals

封装定长读取。保持现有分帧、注册顺序、应答、超时和计数行为。无需新增解码器、包类型或泛型。HTTP API、RPC、客户端与数据库均无变化。

## Decisions

- TryRead 仅供 OnTraffic 同步调用。n 非正、无连接或数据不足时返回 nil 和 false。数据足够时调用一次 Next(n)，成功返回借用切片和 true。
- Next 失败记录到当前事件的 err 字段并返回 nil 和 false。业务在失败时检查 ctx.Err()，遇到读取错误关闭连接，半包直接等待。
- 保留帧头 Peek，确认总长度后调用 ctx.TryRead(size)，成功再调用 RecordPacket 和 accept。连续帧逐个处理，保留末尾半包。

## Risks / Trade-offs

成功读取会推进缓冲区，提前读取帧头会破坏跨事件拼包。返回字节只在当前回调中、下一次缓冲区操作前使用，异步持有时必须复制。
