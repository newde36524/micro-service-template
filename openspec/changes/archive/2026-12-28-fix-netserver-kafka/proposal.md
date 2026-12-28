## Why
启动上下文无法向收包事件传递生产者，设备注册后会立即断开。
## What Changes
按引擎共享推送函数，恢复启动及停机链，等待在途调用后关闭生产者。
## Capabilities
### New Capabilities
- `tcp-queue`：TCP 事件的队列推送与生命周期。
### Modified Capabilities
无。
## Impact
影响 common/netserver 和 listener 注册路径，保留现有 Kafka 消息格式。
