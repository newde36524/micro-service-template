# Asynq 任务执行服务

[job.go](job.go) 使用 [job.yaml](etc/job.yaml) 启动 Asynq Worker。[服务配置](internal/svc/asynqServer.go) 使用 `Cache[0]` 的 Redis 地址和密码，并发数为 20。当前使用默认队列。

## 本地运行

从仓库根目录执行，Redis 启动后再运行 job。Asynqmon 用于查看队列。

```sh
docker compose -f deploy/docker-compose/docker-compose.yml up -d redis asynqmon
(cd apps/job && go run .)
```

另开终端启动 [scheduler](../scheduler/readme.md)。等待下一个分钟边界，检查 `apps/job/logs/access.log` 中的 `demo task exec success`，或查看 [Asynqmon](http://127.0.0.1:8980)。

## 处理流程

- [任务定义](jobtype/demo.go) 提供 `DemoTaskKey`（`demo:task:key`）和 `NewDemoTask`。构造函数将 `DemoParam` 编码成 JSON。scheduler 的默认任务直接使用同一 Key 和空载荷。
- [注册表](internal/logic/routes.go) 将任务交给 [DemoTaskProcesser](internal/logic/demo/demo.go)。示例打印类型与载荷后返回 nil，不调用 RPC 或数据库。
- [ServiceContext](internal/svc/serviceContext.go) 已初始化 DemoRPC、Redis 和数据库模型。扩展任务可复用相应依赖。

处理失败时返回错误，Asynq 按任务选项重试。当前 scheduler 示例最多重试 5 次。新增任务前阅读 [Asynq 规范](../../docs/development/async-tasks.md)，并确认处理器能接受投递方的载荷格式。
