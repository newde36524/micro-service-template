# Spec Delta

## ADDED Requirements

### Requirement: 自然周期收包统计
仪表盘 SHALL 按上海时间显示所选周期的收包增量和历史柱状图，支持 N 分钟、小时、天和自然月，保留进程累计及 QPS。

#### Scenario: 整点与分钟边界
- **WHEN** 14:37 选择每小时或每 5 分钟
- **THEN** 本期分别从 14:00 或 14:35 开始，历史周期互不重叠

#### Scenario: 日历边界
- **WHEN** 上海时间跨越午夜、月初、闰年二月或年初
- **THEN** 按当地日期和真实月长分段，本期只包含边界后的已采集数据

#### Scenario: 计数器重置
- **WHEN** listener 在同一周期内重启
- **THEN** 统计不出现负增量，缺失历史不伪造完整值

### Requirement: 本地历史保留
Prometheus SHALL 使用 90 天保留期并复用原数据卷。

#### Scenario: 配置更新
- **WHEN** 更新已有监控栈
- **THEN** 运行参数显示 90 天，已有历史仍可查询
