# Proposal

## Why

连接上下文已新增批量读取方法，设备处理器仍有未完成的回调。需要统一预读、整帧消费和计数，避免后续读取覆盖已返回的帧，并保证注册失败后不再消费后续数据。

## What Changes

- 接入用户新增的 ReadAll 与双模式 TryRead，保留逐帧业务处理和半包等待。
- **BREAKING** 更新原单参数 TryRead 的调用和测试。消费成功时自动计数，错误通过返回值传递。
- 对齐现有监控构造器和测试，避免重复注册。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `tcp-buffer-read` 支持重复预读和连续整帧读取。

## Impact

涉及 common/netserver、listener 的处理器、监控装配和测试。六字节协议和下发接口保持不变。
