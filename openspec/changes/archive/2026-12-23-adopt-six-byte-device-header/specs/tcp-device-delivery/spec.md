# Spec Delta

## MODIFIED Requirements

### Requirement: 帧解析
系统 SHALL 按 BodyLen、Code、Flag、Dst、Body 的顺序逐帧处理。BodyLen 和 Code 各占 2 字节，使用无符号大端整数。BodyLen 只表示正文字节数。Flag 和 Dst 各占 1 字节，Flag 固定为 0，Dst 为 0 表示上行、1 表示下行。帧长为 6 加 BodyLen，无分隔符。

#### Scenario: 分段与连续帧
- **WHEN** 注册帧分两次到达，后半段紧接完整心跳
- **THEN** 首次等待，第二次依次处理两帧各一次

#### Scenario: 非法输入
- **WHEN** 收到未知功能码、非零 Flag、错误方向、非法长度或非法正文
- **THEN** 关闭连接，帧头已能判断错误时无需等待正文

### Requirement: 注册和保活
设备 SHALL 首帧发送上行注册 0x0001，正文为区分大小写的 [A-Za-z0-9_-] 组成的 1 至 64 字节 ID。服务端 SHALL 以相同功能码和正文、下行方向回应有效注册及后续空正文心跳 0x0002。

#### Scenario: 注册与心跳应答
- **WHEN** 设备依次发送 00 02 00 01 00 00 41 31 和 00 00 00 02 00 00，设备 A1 可注册
- **THEN** 服务端依次返回 00 02 00 01 00 01 41 31 和 00 00 00 02 00 01

#### Scenario: 在线冲突
- **WHEN** 新连接注册已在线 ID
- **THEN** 关闭新连接，原连接仍可收取数据

#### Scenario: 顺序错误
- **WHEN** 未注册就心跳或同一连接再次注册
- **THEN** 关闭违规连接并清理其绑定

#### Scenario: 超时与重连
- **WHEN** 自连接建立或最后一次收到上行数据起满 60 秒未收到新数据，或连接断开
- **THEN** 关闭并清理该连接，允许同 ID 重连

#### Scenario: 已建连但尚未注册
- **WHEN** TCP 已建立但设备尚未完成注册
- **THEN** 该连接不得接收按设备 ID 下发的命令，直接断开不会影响其他设备

#### Scenario: 同一 IP 的不同连接
- **WHEN** 两个设备从同一 IP 的不同端口分别注册不同 ID
- **THEN** 命令仅发往目标 ID 对应的连接，关闭其中一条连接不影响另一条

#### Scenario: 注册应答失败
- **WHEN** 设备注册应答未成功写入
- **THEN** 该设备不可下发，其他连接可重新注册该 ID

#### Scenario: 半包续期
- **WHEN** 服务端收到尚不足以组成完整帧的上行数据
- **THEN** 重置该连接的空闲计时，保留半包等待后续数据

### Requirement: 定向发送
系统 SHALL 通过无需 JWT 的 POST /v1/device/send 调用 listener.Listener/SendData，按 deviceId 向唯一在线连接发送下行 0x0003 帧，data 为 1 至 4096 字节 UTF-8 文本。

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
客户端 SHALL 使用六字节帧头发送上行注册和心跳，仅接受合法下行应答及下发文本。

#### Scenario: 收到错误方向
- **WHEN** 客户端收到上行方向的注册应答、心跳或命令
- **THEN** 终止本次连接，按既有重连策略恢复

#### Scenario: 断线恢复
- **WHEN** 连接中断
- **THEN** 等待 3 秒重连并重新注册，恢复心跳与接收
