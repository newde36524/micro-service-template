## Why
停机时卸载生产者与收包并发读写同一函数，可能提前关闭生产者。
## What Changes
将队列读写及等待逻辑封装到 EventEngine，保留现有上下文结构。
## Capabilities
### Modified Capabilities
- `tcp-queue`：明确并发卸载时序。
## Impact
仅涉及 netserver 内部实现与测试，listener 调用方式保持不变。
