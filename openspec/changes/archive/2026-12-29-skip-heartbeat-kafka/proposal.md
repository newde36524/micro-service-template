## Why
心跳承担 TCP 保活功能，逐次上报会增加 Kafka、iot 和 sys 的负载。

## What Changes
listener 处理完心跳后跳过序列化和投递。保留注册消息、心跳应答、空闲续期和收包统计。

## Capabilities
### Modified Capabilities
- `tcp-queue`：排除心跳帧。
- `iot-forwarding`：明确新注册与历史心跳的转发范围。

## Impact
调整 listener、相关测试与文档。保留既有 Kafka 消息和消费进度，不改 iot、sys 实现。
