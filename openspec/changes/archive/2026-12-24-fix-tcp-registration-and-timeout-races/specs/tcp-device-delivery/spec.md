## ADDED Requirements

### Requirement: 连接状态变更顺序
listener SHALL 对每帧使用前一帧处理后的状态，异常时释放注册占位并终止连接，仅允许当前版本的超时回调决定关闭。

#### Scenario: 连续注册不同标识
- **WHEN** 同一批次包含两个不同 ID 的注册
- **THEN** 仅应答第一帧，关闭并清理绑定

#### Scenario: 续期后旧回调到达
- **WHEN** 新流量已更新计时版本
- **THEN** 旧回调不得关闭连接

#### Scenario: 建连异常
- **WHEN** 建连处理器发生 panic
- **THEN** 事件循环收到关闭动作
