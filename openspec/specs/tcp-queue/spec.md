# tcp-queue Specification

## Purpose

保证 TCP 上行事件使用所属引擎的队列生产者，并在停机时安全回收。明确注册和心跳的投递范围、不同引擎之间的隔离规则及推送失败时的错误传递方式。

## Requirements

### Requirement: 引擎级队列推送
引擎 SHALL 向本实例各事件提供启动时安装的推送函数，Kafka 处理器 SHALL 继续生命周期链并在关闭前等待在途推送。listener SHALL 跳过心跳投递，成功注册时以绑定设备 ID 作 key、原始上行 Packet JSON 作 value 投递一次。

#### Scenario: 注册与心跳
- **WHEN** 设备成功注册后发送心跳
- **THEN** 注册只入队一次，心跳正常应答、续期和计数，不调用队列推送函数

#### Scenario: 隔离与错误
- **WHEN** 其他引擎未配置队列或当前推送返回错误
- **THEN** 未配置者返回 ErrQueuePusherNotFound，当前推送错误原样返回

#### Scenario: 停机
- **WHEN** Kafka 处理器后还注册了生命周期回调
- **THEN** 启动及停机回调各执行一次，停机完成后推送返回 ErrQueuePusherNotFound

#### Scenario: 并发卸载
- **WHEN** 多个事件正在推送时卸载推送函数
- **THEN** 引擎等待所有在途推送返回才完成卸载，后续推送返回 ErrQueuePusherNotFound

#### Scenario: 半包、合包及非法数据
- **WHEN** 先收到半个注册帧，再收到剩余部分、两个完整心跳及一个非法帧
- **THEN** 半包阶段无消息，补齐后仅投递一次注册，两个心跳均正常应答，非法帧、应答及下行数据不投递

### Requirement: 本地 Kafka 接入
本地 Compose SHALL 向宿主机通告 127.0.0.1:9092，启动时初始化单分区单副本的 listener-topic，保持按需自动建主题关闭。

#### Scenario: 全新实例接收注册消息
- **WHEN** 全新 Kafka 启动并完成初始化，宿主机运行的 listener 收到有效注册帧
- **THEN** 无需手工创建主题或配置主机名，消费者可从 listener-topic 读回注册消息
