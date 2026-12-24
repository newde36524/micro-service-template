# devserver-ports Specification

## Purpose

确保本地同时运行多个应用时，各应用的开发服务能够独立监听，已有的监控抓取目标能按端口准确访问对应应用的指标。

## Requirements

### Requirement: 开发端口独立
apps 下所有应用的默认 DevServer.Port SHALL 互不重复，并与已有 Prometheus 抓取地址一致。

#### Scenario: 加载六个应用的默认配置
- **WHEN** 分别加载 client、admin、listener、sys、job 和 scheduler 的默认配置
- **THEN** 依次得到 6061、6062、6063、6064、6065、6066，业务监听地址保持不变

#### Scenario: 对照已有抓取目标
- **WHEN** 核对 client-api、admin-api 和 listener 的 Prometheus 配置
- **THEN** 目标端口分别与对应应用的 6061、6062、6063 一致
