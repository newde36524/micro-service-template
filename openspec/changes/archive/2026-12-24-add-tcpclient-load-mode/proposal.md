# Proposal

## Why

现有 tcpclient 每个进程只能模拟一台设备，逐包打印日志。需要用同一客户端模拟多台设备持续在线，核对 listener 的在线数、收包速率和异常表现。

## What Changes

- 显式启用压测模式，指定设备数、建连速率、心跳间隔和运行时间。保留原有单设备用法。
- 为每台设备生成稳定 ID，完成注册、保活、接收下发和限速重连。
- 周期输出汇总，结束时报告峰值在线、心跳收发、异常及延迟，支持中断退出。

## Capabilities

### New Capabilities

- `tcp-client-load` 多设备长连接压测及结果统计。

### Modified Capabilities

- 无。

## Impact

仅调整 apps/listener/cmd/tcpclient 及 apps/listener/README.md，复用现有协议和设备校验。无需修改 listener 服务端、netserver、监控配置或 Makefile。
