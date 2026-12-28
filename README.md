# micro-service-template

基于 go-zero 的 Go 微服务模板。项目将 HTTP API、TCP 设备接入、设备消息消费、内部 gRPC 服务、异步任务执行和定时调度拆成可独立运行的应用。

## 服务架构

| 应用                                   | 职责                                                                          |
| -------------------------------------- | ----------------------------------------------------------------------------- |
| `client`                             | 提供用户端 HTTP API                                                           |
| `admin`                              | 提供管理端 HTTP API                                                           |
| [`listener`](apps/listener/README.md) | 管理设备 TCP 长连接，将注册帧和心跳帧发送到 Kafka，通过 gRPC 提供消息下发服务 |
| [`iot`](apps/iot/README.md)           | 消费 `kafka` 中的上行消息 gRPC 处理数据                                     |
| `sys`                                | 提供多个应用共用的内部 gRPC 服务                                              |
| `job`                                | 注册并执行 Asynq 异步任务                                                     |
| `scheduler`                          | 按计划向 Asynq 队列投递任务                                                   |

```mermaid
flowchart LR
    client -->|gRPC| sys
    admin -->|gRPC| sys
    client -->|gRPC 下发消息| listener
    listener <-->|TCP| device["设备"]
    listener -->|注册帧、心跳帧、数据帧等| kafka["Kafka（listener-topic）"]
    kafka -->|消费上行消息| iot
    iot -->|gRPC| sys
    listener -.->|可调用 gRPC| sys
    client -->|异步任务| queue["Asynq 队列（Redis）"]
    scheduler -->|定时投递| queue
    queue --> job
    job -->|gRPC| sys
```

## Listener TCP 监控

[Listener 的 Grafana 看板](apps/listener/README.md#grafana-监控看板)展示在线连接数、收包 QPS、资源占用、上行处理耗时和异常趋势。

![Listener TCP 的 Grafana 监控看板](img/tcp_grafana_dashboards.png)

## 基础设施

MySQL 存储业务数据，Atlas 管理表结构变更。Redis 提供缓存和 Asynq 任务队列。Kafka 在 `listener` 和 `iot` 之间传递设备上行消息。开发环境通过 Docker Compose 管理基础依赖和可观测性组件，可在 Grafana 中查看指标、链路追踪和日志。

开发约定与常用命令见 [AGENTS.md](AGENTS.md)。

双节点部署见 [Kubernetes 部署说明](deploy/k8s/README.md)。
