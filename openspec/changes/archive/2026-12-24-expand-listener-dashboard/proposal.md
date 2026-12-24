## Why

现有面板无法同时查看连接负载、进程资源、上行延迟和异常，压测后难以区分连接清理与业务故障。

## What Changes

- 保留已有收包和连接统计，补充概览、资源、性能和分类异常面板。

## Capabilities

### New Capabilities

- 无。

### Modified Capabilities

- `tcp-metrics` 扩展 Grafana 指标展示。

## Impact

仅修改现有文件供应的面板 JSON 与规范。复用已有采集数据。
