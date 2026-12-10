# K3s 链路追踪与日志部署方案

现有 Grafana 已接入 Prometheus。仓库的 Compose 配置已有 Tempo、Loki 和 Alloy。本次将在 K3s 的 `observability` 命名空间部署对应组件。

- Tempo 和 Loki 使用单实例及 `local-path` 持久卷，调度到 `ms-server`，集群内通过 ClusterIP 访问。
- Alloy 以 DaemonSet 运行在两个节点，通过只读挂载采集 `microservice` 命名空间的容器日志。Loki 标签使用命名空间、应用、Pod 和容器名，Trace ID 保留在结构化日志中。
- 更新 K3s 应用配置渲染，为五个应用设置各自的 OpenTelemetry 服务名及 `tempo.observability.svc.cluster.local:4317` OTLP gRPC 地址。采用现有开发配置中的全量采样。滚动应用配置，并保留各应用当前使用的镜像。
- Grafana 增加 Tempo 和 Loki 数据源，验证能查询一次 `GET /v1/demo/ping` 的跨节点链路，并在 Loki 按同一 Trace ID 找到应用日志。异步应用验证能采集日志，实际 span 取决于应用已有埋点。

HTTP API、RPC 契约、数据库表、字段及索引无变更。当前集群中的数据库、Redis 和 Prometheus 无需重启。
