# micro-service-template

基于 go-zero 的 Go 微服务模板。项目将 HTTP API、内部 gRPC 服务、异步任务执行和定时调度拆成可独立运行的应用。

## 服务架构

| 应用 | 职责 |
| --- | --- |
| `client` | 提供用户端 HTTP API |
| `admin` | 提供管理端 HTTP API |
| `sys` | 提供多个应用共用的内部 gRPC 服务 |
| `job` | 注册并执行 Asynq 异步任务 |
| `scheduler` | 按计划向 Asynq 队列投递任务 |

```mermaid
flowchart LR
    client -->|gRPC| sys
    admin -->|gRPC| sys
    client -->|异步任务| queue["Asynq 队列（Redis）"]
    scheduler -->|定时投递| queue
    queue --> job
    job -->|gRPC| sys
```

## 基础设施

MySQL 存储业务数据，Atlas 管理表结构变更。Redis 提供缓存和 Asynq 任务队列。开发环境通过 Docker Compose 管理基础依赖和可观测性组件，可在 Grafana 中查看指标、链路追踪和日志。

开发约定与常用命令见 [AGENTS.md](AGENTS.md)。

双节点部署见 [Kubernetes 部署说明](deploy/k8s/README.md)。
