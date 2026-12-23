# Design

## Context

用户新增 ReadAll 和双模式 TryRead。当前处理器先看两字节长度再收集所有帧，可能在注册被拒绝前提前消费心跳，非法长度也可能推迟到正文齐全才被发现。Peek 借用的数据在 Discard 后无法保证有效。

## Goals / Non-Goals

保留用户给出的读取签名、Encode(Packet)、HeadLen 和链式 Regist。沿用六字节帧、连接绑定和计数语义，HTTP、RPC、客户端线协议和数据库不变。

## Decisions

- TryRead(false) 使用 Peek。TryRead(true) 使用 Next 消费完整帧，立即复制结果再计数，底层错误直接返回。ReadAll 检查每次成功是否推进缓冲区。
- OnTraffic 调用一次 ReadAll。回调预读 HeadLen，校验方向、功能码、长度和当前注册顺序，再用 TryRead(packet.Size(), true) 取整帧，将正文绑定到 packet.Data，在回调内同步调用 accept。成功才继续读取；失败立即关闭。回调返回完整帧供 ReadAll 收集，listener 不再二次遍历。
- 应答按值修改 Dst，沿用 Encode(Packet) 和实际正文长度。测试覆盖预读、整帧、半包、写失败、后续帧异常和注册拒绝。
- 保留无参监控构造器，服务级复用计数器和在线指标，测试使用隔离的注册表。更新旧 TryRead 和 RecordPacket 测试，保留计数检查。

## Risks / Trade-offs

返回稳定帧需要复制，批量返回额外持有切片直至回调结束。保持协议解析和注册状态在 listener 内，避免引入通用协议层。
