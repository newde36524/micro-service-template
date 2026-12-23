## ADDED Requirements

### Requirement: 客户端地址快照
连接上下文 SHALL 提供建连时保存的客户端地址，超时相关错误日志 SHALL 使用该快照和连接编号。

#### Scenario: 超时关闭失败
- **WHEN** 已续期连接到期且关闭请求失败
- **THEN** 日志包含建连时的客户端地址，时间轮不访问原始连接的地址
