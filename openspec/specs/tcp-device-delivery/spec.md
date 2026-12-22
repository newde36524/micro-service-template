# tcp-device-delivery Specification

## Purpose

让硬件通过 TCP 注册自定义标识并用心跳维持在线状态，让内网联调人员通过用户端接口向指定在线设备发送数据，并明确区分服务端受理和设备实际接收。

## Requirements

### Requirement: 帧解析
系统 SHALL 按 1 字节类型、2 字节大端无符号正文长度、指定字节数正文逐帧处理。

#### Scenario: 分段与连续帧
- **WHEN** 注册帧分两次到达，后半段紧接完整心跳
- **THEN** 首次等待，第二次依次处理两帧各一次

#### Scenario: 非法输入
- **WHEN** 收到未知或仅允许下行的类型、非法长度或非法正文
- **THEN** 关闭连接，帧头已能判断错误时无需等待正文

### Requirement: 注册和保活
设备 SHALL 首帧发送 0x01，正文为区分大小写的 [A-Za-z0-9_-] 组成的 1 至 64 字节 ID。服务端 SHALL 原帧回应有效注册及后续空正文心跳 0x02。

#### Scenario: 在线冲突
- **WHEN** 新连接注册已在线 ID
- **THEN** 关闭新连接，原连接仍可收取数据

#### Scenario: 顺序错误
- **WHEN** 未注册就心跳或同一连接再次注册
- **THEN** 关闭违规连接并清理其绑定

#### Scenario: 超时与重连
- **WHEN** 连接建立或最近有效注册、心跳后满 60 秒未收到有效帧，或连接断开
- **THEN** 关闭并清理该连接，允许同 ID 重连，半包不续期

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

### Requirement: 模拟硬件
客户端 SHALL 使用指定 ID 注册、保活并显示下发文本。

#### Scenario: 断线恢复
- **WHEN** 连接中断
- **THEN** 等待 3 秒重连并重新注册，恢复心跳与接收
