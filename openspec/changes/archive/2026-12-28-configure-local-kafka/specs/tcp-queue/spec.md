## ADDED Requirements

### Requirement: 本地 Kafka 接入
本地 Compose SHALL 向宿主机通告 127.0.0.1:9092，启动时初始化单分区单副本的 listener-topic，保持按需自动建主题关闭。

#### Scenario: 全新实例接收注册消息
- **WHEN** 全新 Kafka 启动并完成初始化，宿主机运行的 listener 收到有效注册帧
- **THEN** 无需手工创建主题或配置主机名，消费者可从 listener-topic 读回注册消息
