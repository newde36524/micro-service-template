# Asynq 定时调度服务

scheduler 按进程本地时区向 Redis 投递任务，由 [job](../job/README.md) 执行。当前示例每分钟投递一次 `demo:task:key`，载荷为空，最大重试次数为 5。

## 本地运行

按 [job 启动步骤](../job/README.md#本地运行)启动 Redis 和 job，然后在仓库根目录的新终端运行以下命令。

```sh
(cd apps/scheduler && go run .)
```

查看注册日志 `Successfully registered periodic task`，再到 job 的日志确认实际执行。避免同时启动多个调度实例重复投递。

## 修改定时规则

1. [scheduler.go](scheduler.go) 加载 [scheduler-api.yaml](etc/scheduler-api.yaml)，随后调用 [LoadCronConf](internal/config/config.go) 重建 `CronConf`。只修改 YAML 中的 `CronConf` 会被覆盖。默认表达式为 `* * * * *`。
2. [Register](internal/logic/register.go) 遍历规则，按 `TaskType` 构造空载荷任务并注册。新增规则需复用 [jobtype](../job/jobtype/) 的 Key，确保 job 已注册对应处理器。
3. [调度器](internal/svc/scheduler.go) 使用 `Cache[0]` 和 `time.Local`。若触发时间不符合预期，检查进程时区和 Redis 地址。带参数任务还需调整任务构造方式，见[异步任务规范](../../docs/development/async-tasks.md)。
