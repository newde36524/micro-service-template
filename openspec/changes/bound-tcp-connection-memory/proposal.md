# Proposal

## Why

listener 在拆包失败后仍保留错误前缀，持续来流会刷新计时并累积未读数据。注册异常和缓冲区复用还会影响重连与帧内容。

## What Changes

- 逐帧处理并传播错误，仅保留合法半包，保持半包续期。
- 消费前复制数据，检查短消费和读取进度。
- 注册失败或 panic 回滚占位，关闭时隔离新旧连接。
- 每次有效且目标在线的 RPC 只提交一次异步写入，不限制发送频率或积压字节数。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `tcp-buffer-read` 明确短消费及切片有效期。
- `tcp-device-delivery` 限制接收残留，明确单次异步提交语义、异常退出与重连行为。

## Impact

涉及 common/netserver、apps/listener 和 apps/client 下发链路回归。沿用现有协议、错误映射和依赖。慢设备可能导致发送队列占用持续增长。
