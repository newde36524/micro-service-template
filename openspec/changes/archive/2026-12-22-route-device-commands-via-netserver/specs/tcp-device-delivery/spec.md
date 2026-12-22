# Spec Delta

## MODIFIED Requirements

### Requirement: 定向发送
系统 SHALL 通过无需 JWT 的 POST /v1/device/send 调用 listener.Listener/SendData，按 deviceId 向唯一在线连接发送 0x03 帧，data 为 1 至 4096 字节 UTF-8 文本。

#### Scenario: 收到有效请求
- **WHEN** HTTP 请求未带令牌，参数合法，目标在线且异步写入受理
- **THEN** 仅向目标提交原文，返回 accepted=true，无需设备回执

#### Scenario: 拒绝非法请求
- **WHEN** HTTP、RPC 参数非法
- **THEN** 返回对应错误，不下发

#### Scenario: 下发失败
- **WHEN** 设备离线、写入提交失败或 RPC 不可用
- **THEN** 分别返回可区分的错误，不缓存或自动重试

#### Scenario: 远端地址复用
- **WHEN** 设备 A 断开时存在并发下发，设备 B 随后使用相同的 IP 和端口连接
- **THEN** 发给 A 的命令不得提交给 B，A 离线后返回离线错误，旧连接清理不得影响 B
