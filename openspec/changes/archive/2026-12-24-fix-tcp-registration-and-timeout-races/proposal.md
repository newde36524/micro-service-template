## Why
批量拆帧使用过期注册状态，异常退出可能遗留占位，迟到的时间轮回调可能关闭活跃连接。这些情况会导致心跳漏答、设备无法重新注册或意外离线。
## What Changes
逐帧处理并传播错误，回滚占位，串行化续期与超时决策，同步启停。
## Capabilities
### Modified Capabilities
- tcp-device-delivery
## Impact
common/netserver 与 apps/listener。保留原异步发送策略。
