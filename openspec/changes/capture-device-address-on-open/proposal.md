# Proposal

## Why

PacketHandler.OnOpen 为空，注册和关闭各自读取远端地址。连接建立时即可记录地址，硬件 ID 则由首个注册帧提供。

## What Changes

- 在 OnOpen 将远端 IP 和端口关联到当前连接，继续执行管道。
- 注册成功才允许按设备 ID 下发，断开时根据同一连接状态解绑。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `tcp-device-delivery`: 明确建连未注册时的下发限制与同 IP 多连接隔离。

## Impact

仅调整 apps/listener 的 PacketHandler 与相关测试，复用 common/netserver 的地址连接池。
