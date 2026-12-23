# Proposal

## Why

进程累计量无法直接比较自然时段流量。本地 Prometheus 仅保留十五天，无法覆盖完整月份，需提供可切换的分时统计并延长保留期。

## What Changes

- 增加周期选择、本期收包与历史柱状图，保留进程累计值和 QPS。
- 将本地 Prometheus 保留期延长至 90 天。

## Capabilities

### Modified Capabilities

- `tcp-metrics`: 按自然时间统计上行收包并保留历史。

## Impact

仅调整本地监控栈和使用说明，增加磁盘占用。
