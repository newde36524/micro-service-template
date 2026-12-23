# Tasks

## 1. TCP 指标

- [x] 1.1 实现并注册 OnlineHandler，独立 Registry 验证启动零值、并发建连、超时及重复关闭。
- [x] 1.2 实现 RecvPackHandler 与 QPSHandler，接入拆帧循环，验证半包、粘包、注册失败、心跳与下行不重复计数。
- [x] 1.3 加载 listener DevServer 配置，实际请求 /metrics 核对类型、零值、无高基数标签和重复注册安全。

## 2. 监控平台

- [x] 2.1 配置 Prometheus 抓取和 Grafana 自动加载仪表盘，验证 Compose、目标 up、数据源、面板查询和一分钟 rate。
- [x] 2.2 补充本地启动及查询说明，用两个 TCP 客户端验证在线数变化、收包累计、QPS 与停服状态。
- [x] 2.3 gofmt、go test -race ./common/netserver/... ./apps/listener/... ./apps/client/... 和 make lint，复查自动修复并复测，严格校验 OpenSpec。业务接口未变，无需生成代码。
