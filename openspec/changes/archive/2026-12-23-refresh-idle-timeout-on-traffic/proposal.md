# Proposal

## Why

通用空闲计时应以 TCP 收到数据为准，业务处理器无需手动标记完整帧。原实现要求每个协议处理器主动续期，遗漏调用会让持续收到数据的连接意外超时。

## What Changes

- 每次 OnTraffic 续期，移除有效帧标记和 Refresh。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `tcp-device-delivery`: 半包也会重置空闲期限。

## Impact

common/netserver、apps/listener 和联调文档。
