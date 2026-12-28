# harness-verification Specification

## Purpose

为模板提供可追踪的工程经验提醒和 RPC 变更验证依据，使开发者能复查实际调用方覆盖情况、重放历史漏召回案例并人工决定是否调整经验。

## Requirements

### Requirement: 契约验证覆盖

项目 SHALL 按修改的契约选择服务端与依赖方，区分测试通过、仅编译、失败和未知。

#### Scenario: 共享消息被修改
- **WHEN** 修改 sys.proto 或 demo.proto
- **THEN** 覆盖 sys、client、admin 和 job，无测试包不计测试通过

#### Scenario: 下发接口被修改
- **WHEN** 修改 listener.proto
- **THEN** 覆盖 listener 与 client，凭据过期时不得沿用之前的通过结果

#### Scenario: 单独修改生成文件
- **WHEN** 仅修改已映射生成文件
- **THEN** 报告源定义未变，保留合法重新生成的可能，不直接判为失败

### Requirement: 经验评估可复核

系统 SHALL 区分短期任务与长期偏好，允许隔离重放并保留规则审核权。

#### Scenario: 临时开发任务
- **WHEN** 要求临时修改生成文件且未拒绝提醒
- **THEN** 输出已审核的对应经验，且不创建长期偏好

#### Scenario: 明确拒绝提醒
- **WHEN** 明确要求本次不要提醒或仅引用案例
- **THEN** 不输出对应经验，不改变已审核规则

#### Scenario: 比较评估结果
- **WHEN** 对同一批标注任务重复评估
- **THEN** 可检查漏报、误报、样本量和对应建议，日常指标和启用规则均不受影响
