# micro-service-template

基于 go-zero 的 Go 微服务模板。七个应用独立启动，覆盖 HTTP API、设备 TCP 接入、Kafka 消费、内部 gRPC 服务和 Asynq 任务调度。

[本地开发](docs/development/local-dev.md) · [应用与端口](apps/readme.md) · [公共组件](common/readme.md) · [开发规范](AGENTS.md) · [Kubernetes 部署范围](deploy/k8s/README.md)

## 服务架构

| 应用                                 | 职责                                                                                                |
| ------------------------------------ | --------------------------------------------------------------------------------------------------- |
| [client](apps/client/readme.md)       | 提供用户端 HTTP API 网关                                                                            |
| [admin](apps/admin/readme.md)         | 提供管理端 HTTP API 网关                                                                            |
| [listener](apps/listener/README.md)   | 管理 TCP 长连接，投递注册消息并应答心跳，接收和下发设备请求                                             |
| [iot](apps/iot/README.md)             | kafka 消费者，通过 gRPC 将每条上行消息转发给 sys，解耦TCP连接和具体业务，避免发布服务时断开已有连接 |
| [sys](apps/sys/readme.md)             | 系统核心服务，多端调用                                                                              |
| [scheduler](apps/scheduler/readme.md) | 按计划向 Asynq 队列投递任务                                                                         |
| [job](apps/job/README.md)             | 提供异步任务注册，从 Redis 中的 Asynq 队列取出payload 并执行任务                                   |

```mermaid
flowchart LR
    client -->|gRPC| sys
    admin -->|gRPC| sys
    client -->|gRPC 下发消息| listener
    listener <-->|TCP| device["设备"]
    listener -->|注册帧、数据帧等| kafka["Kafka（listener-topic）"]
    kafka -->|消费上行消息| iot
    iot -->|gRPC| sys
    client -.->|可投递任务| queue["Asynq 队列（Redis）"]
    scheduler -->|定时投递| queue
    queue --> job
    job -.->|可调用 gRPC| sys
```

实线表示当前业务调用，虚线表示已初始化的依赖。当前仅注册帧投递至 Kafka，心跳由 listener 本地应答。设备文本数据帧由服务端下发。要验证上行链路，请分别查看设备的 TCP 应答、Kafka 消费进度和 sys 终端输出。

## 快速启动

使用 [go.mod](go.mod) 指定的 Go 1.26.0 或更高版本及 Docker Compose。以下命令从仓库根目录执行。仅验证 HTTP 示例时，先启动 Redis，再启动 client。

```sh
docker compose -f deploy/docker-compose/docker-compose.yml up -d redis
(cd apps/client && go run .)
```

在另一个终端请求示例接口，响应中应包含 `hello world`。

```sh
curl -fsS http://127.0.0.1:9002/v1/helloworld
```

- 联调设备上行时，按 [IoT 运行步骤](apps/iot/README.md#本地运行)启动 Kafka、sys、iot 和 listener，再运行测试客户端。
- 联调设备下发时，保持设备在线，通过 [client](apps/client/readme.md#向在线设备下发文本) 提交文本。
- 验证定时任务时，按 [scheduler 说明](apps/scheduler/readme.md)启动 job 与 scheduler。

## Listener TCP 监控

[Listener 的 Grafana 看板](apps/listener/README.md#grafana-监控看板)展示在线连接数、收包 QPS、资源占用、上行处理耗时和异常趋势。

![Listener TCP 的 Grafana 监控看板](img/tcp_grafana_dashboards.png)

## 基础设施

MySQL 存储业务数据，[Atlas](atlas/README.md) 管理表结构。[Redis 与 Asynq](docs/development/async-tasks.md) 负责缓存及异步任务，[Kafka](docs/development/kafka.md) 传递设备上行消息。Compose 提供本地依赖和可观测性组件。现有 [Kubernetes 部署](deploy/k8s/README.md) 覆盖五个应用，未包含设备链路。
