# Proposal

## Why

listener 已监听 TCP，但无法把硬件自定义 ID 对应到在线连接。client 需要按 ID 向指定设备下发数据。

## What Changes
- 新增 listener/cmd/tcpclient 模拟硬件联调。

- 定义注册、心跳和下发帧，增加专用 TCP Handler。
- 修复默认处理器注册，支持有效帧续期和断开清理。
- 增加 Listener.SendData 和 client 下发接口，区分离线和写入失败。

## Capabilities

### New Capabilities
- `tcp-device-delivery`: 设备注册、保活与定向下发。

### Modified Capabilities

无。

## Impact

涉及 common/netserver、apps/listener、apps/client 和硬件端协议。复用 listener 现有 RPC 端口，保留 Ping，无数据库变更。
