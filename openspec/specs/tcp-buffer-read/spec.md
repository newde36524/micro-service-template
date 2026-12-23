# tcp-buffer-read Specification

## Purpose

为 TCP 事件处理器提供按字节数尝试读取的能力，数据不足时保留缓冲区内容，由业务判断完整帧长度、处理协议并统计收包。

## Requirements

### Requirement: 定长读取
ConnContext SHALL 提供 TryRead(n int, isFullyReadOne bool) ([]byte, bool, error)，支持非阻塞预读和整帧消费。

#### Scenario: 数据不足
- **WHEN** 缓冲区不足 n 字节或上下文没有连接
- **THEN** 返回 nil、false、nil，不消费数据，不计数

#### Scenario: 数据完整
- **WHEN** 数据充足且调用方指定整帧消费
- **THEN** 消费前 n 字节，返回独立数据、true、nil，仅增加一次收包计数

#### Scenario: 重复预读
- **WHEN** 数据充足且调用方指定预读
- **THEN** 返回前 n 字节、true、nil，不消费数据或增加计数

#### Scenario: 无效长度
- **WHEN** n 小于或等于零
- **THEN** 返回 nil、false、nil，不消费字节

#### Scenario: 底层读取失败
- **WHEN** 预读或消费出现错误
- **THEN** 返回 nil、false 和错误，不计数，listener 停止读取并关闭连接

### Requirement: 连续读取
ReadAll SHALL 重复调用业务回调并按序收集完整帧，遇到半包停止，遇到错误返回此前成功的帧和错误。

#### Scenario: 连续帧和半包
- **WHEN** 收到注册帧、心跳帧和下一帧前缀
- **THEN** 按序处理注册和心跳，保留前缀，计数增加两次，后续读操作不覆盖已收集的数据

#### Scenario: 处理失败
- **WHEN** 注册因 ID 冲突被拒绝且后面还有心跳
- **THEN** 注册帧计数一次，停止读取，后面的心跳不消费、不计数

#### Scenario: 回调未消费数据
- **WHEN** 回调报告成功但缓冲区未推进
- **THEN** 返回错误以防止无限循环
