## Why
时间轮异步关闭失败时需要定位客户端，但连接释放后远端地址可能已被清空。建连时保存地址字符串可以避免后台访问事件循环持有的地址。
## What Changes
为事件上下文提供客户端地址，为超时错误日志附加该地址。
## Capabilities
### Modified Capabilities
- tcp-device-delivery
## Impact
common/netserver 及其测试。
