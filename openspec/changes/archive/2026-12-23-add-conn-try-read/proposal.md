# Proposal

## Why

设备处理器需要反复检查接收缓冲区再读取指定字节。把定长读取封装到连接上下文可以减少重复判断，避免半包时提前消费数据。

## What Changes

- 新增 ConnContext.TryRead(n int) ([]byte, bool)，数据齐全才消费。
- listener 先窥读帧头确定总长，再尝试读取整帧。协议、应答和计数仍在业务层。

## Capabilities

### New Capabilities

- `tcp-buffer-read` 提供非阻塞定长读取。

### Modified Capabilities

无。

## Impact

涉及 common/netserver、apps/listener 的处理器和测试。
