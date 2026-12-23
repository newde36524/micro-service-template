# Proposal

## Why

事件上下文嵌入收包处理器，造成数据与监控行为耦合。现有收包速率已由 Prometheus 根据累计值计算，可以合并重复的处理职责。

## What Changes

- 独立注册在线与收包处理器，移除 QPSHandler。

## Capabilities

无外部行为变更，沿用 tcp-metrics 主规范。

## Impact

common/netserver 和 apps/listener 的管道注册及测试。
