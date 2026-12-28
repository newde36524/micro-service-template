## MODIFIED Requirements
### Requirement: 引擎级队列推送
引擎 SHALL 向本实例各事件提供启动时安装的推送函数，Kafka 处理器 SHALL 继续生命周期链并在关闭前等待在途推送。

#### Scenario: 注册与心跳
- **WHEN** 设备成功注册后发送心跳
- **THEN** 注册消息入队一次，心跳正常应答且不入队

#### Scenario: 隔离与错误
- **WHEN** 其他引擎未配置队列或当前推送返回错误
- **THEN** 未配置者返回 ErrQueuePusherNotFound，当前推送错误原样返回

#### Scenario: 停机
- **WHEN** Kafka 处理器后还注册了生命周期回调
- **THEN** 启动及停机回调各执行一次，停机完成后推送返回 ErrQueuePusherNotFound

#### Scenario: 并发卸载
- **WHEN** 多个事件正在推送时卸载推送函数
- **THEN** 引擎等待所有在途推送返回才完成卸载，后续推送返回 ErrQueuePusherNotFound
