# Proposal

## Why

目前连接池和设备表都持有 gnet.Conn，命令绕过 NetServer.Send。让连接池统一负责发送，并确保地址复用时不会串发。

## What Changes

- PacketHandler 维护设备 ID 到远端地址的映射，保留帧解析与本连接应答。
- SendData 按地址调用 NetServer.Send，覆盖断开与地址复用的竞争场景。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `tcp-device-delivery`: 明确定向发送遇到地址复用时的隔离行为。

## Impact

影响 apps/listener 和 common/netserver。client、模拟硬件及现有接口保持兼容。
