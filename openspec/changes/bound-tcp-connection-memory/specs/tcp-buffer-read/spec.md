# Spec Delta

## ADDED Requirements

### Requirement: 消费结果与缓冲区所有权
TryRead SHALL 仅在实际消费恰好 n 字节且无错误时交付独立整帧并计数。预读视图仅保证在下一次连接缓冲区操作前有效。

#### Scenario: 底层复用内存
- **WHEN** 底层消费时立即改写原切片并继续读取下一帧
- **THEN** 已交付的完整帧内容保持不变

#### Scenario: 短消费
- **WHEN** 底层消费不足 n 字节且未返回错误
- **THEN** 返回 nil、false 和非空错误，不计数，listener 关闭连接
