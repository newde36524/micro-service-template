# Spec Delta

## Purpose

为 TCP 事件处理器提供按字节数尝试读取的能力，数据不足时保留缓冲区内容，由业务判断完整帧长度、处理协议并统计收包。

## ADDED Requirements

### Requirement: 定长读取
ConnContext SHALL 提供 TryRead(n int) ([]byte, bool)，在当前流量事件内非阻塞地读取指定字节数，不自动计包。

#### Scenario: 数据不足
- **WHEN** 缓冲区不足 n 个字节且 n 为正
- **THEN** 返回 nil 和 false，不消费数据，不产生错误，补齐后可重新读取

#### Scenario: 数据完整
- **WHEN** 缓冲区至少包含 n 个字节且 n 为正
- **THEN** 按序消费前 n 字节并返回这些字节和 true，剩余字节留给下一次读取

#### Scenario: 无效长度
- **WHEN** n 小于或等于零
- **THEN** 返回 nil 和 false，不消费字节

#### Scenario: 底层读取失败
- **WHEN** 数据已足够但底层读取返回错误
- **THEN** 返回 nil 和 false，通过 ctx.Err() 暴露错误，listener 停止解析并关闭连接
