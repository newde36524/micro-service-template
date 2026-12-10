# K3s 链路追踪与日志

在现有 Grafana 中查询五个微服务的 stdout/stderr 日志与已上报链路。通过 client 到 sys 的跨节点请求验证 Tempo 中的 HTTP 和 gRPC span，以及 Loki 中对应的应用日志。

## 部署与查询

Tempo、Loki 和 Grafana 在 `observability` 命名空间。Alloy 在两个节点上各运行一个实例。Tempo 与 Loki 的保留期均配置为 48 小时。

Grafana 使用本机 3000 端口转发。在 Explore 选 Tempo 后按 Trace ID 查询，选 Loki 后可用 `{namespace="microservice", app="client"}` 查看应用日志。Loki 的结构化日志中包含 Trace ID 时，Grafana 可用配置的链接跳转到 Tempo。

链路与日志采集组件可用 `python3 deploy/k8s/observability/deploy-tracing.py` 应用到已有 Grafana 的集群。该命令使用当前 kubeconfig，支持通过 `KUBECTL` 选择集群匹配的 kubectl。应用发布时设置 `OTLP_GRPC_ENDPOINT=tempo.observability.svc.cluster.local:4317` 可为渲染出的应用配置启用 OTLP。

部署已确认五个应用的日志进入 Loki，并用 Trace ID `f2d5dffb105595115e5dd1fa64cf74b7` 在 Tempo 和 Loki 查到同一次跨节点请求的 client 与 sys 数据。scheduler 已接入日志，其当前启动流程未初始化追踪组件。
