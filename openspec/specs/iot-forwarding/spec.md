# iot-forwarding Specification

## Purpose

使设备注册消息及历史积压消息通过独立的 Kafka 消费组逐条转发至系统服务，在 RPC 临时不可用时保留当前消费进度，便于从日志核对上行数据。

## Requirements

### Requirement: 上行消息转发与打印
apps/iot SHALL 使用独立消费组订阅 listener-topic，逐条通过网络调用 Sys.PrintIotMessage，sys SHALL 在日志记录收到的 key 和完整消息体。

#### Scenario: 设备上行
- **WHEN** 新设备注册后连续发送三次心跳，队列无历史积压且 RPC 正常
- **THEN** iot 仅转发注册消息的原始 key 和 value，成功后提交消费进度，不因新心跳发起 RPC

#### Scenario: 历史心跳
- **WHEN** 队列中仍有旧版本写入的心跳
- **THEN** iot 继续按原有规则转发，不删除消息或重置偏移量

#### Scenario: 历史注册消息
- **WHEN** 读取 key 为空的既有注册消息
- **THEN** 仍转发并打印原始消息体

#### Scenario: RPC 暂时不可用
- **WHEN** 当前 RPC 调用失败后恢复服务
- **THEN** 限速重试当前消息直到成功，再处理后续消息，停机时可以取消等待且不提交未成功的消息
