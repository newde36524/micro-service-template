# Asynq 任务与定时调度

[调度服务](../../apps/scheduler/readme.md) 决定何时投递，[任务服务](../../apps/job/README.md) 执行任务。它们通过 Redis 中的 Asynq 队列通信。设备注册消息使用独立的 [Kafka 消费链路](kafka.md)。

## 新增任务

1. 在 [jobtype](../../apps/job/jobtype/demo.go) 按模块定义唯一任务 Key、参数和构造函数。业务投递方复用定义，使用 [common/producer](../../common/producer/producer.go) 的 `Publish` 或 `DelayedPublish`。通过 ServiceContext 提供依赖，注意已有 `producerSrv` 字段是包内私有字段。
2. 在 `apps/job/internal/logic/<模块>/` 实现 `ProcessTask`，在 [routes.go](../../apps/job/internal/logic/routes.go) 调用 `mux.Handle` 注册同一 Key。成功返回 nil，失败返回错误，重试次数由任务选项决定。写入应能处理重复执行。
3. 定时任务由 [LoadCronConf](../../apps/scheduler/internal/config/config.go) 定义规则，[Register](../../apps/scheduler/internal/logic/register.go) 统一投递。当前注册路径使用空载荷，需要参数时应改用对应任务构造函数，并与消费端一起验证。

## 验证

确保投递方和执行方连接同一 Redis，并使用对应的队列。启动 job 后再启动 scheduler。可在 [Asynqmon](http://127.0.0.1:8980) 检查等待、重试和已归档的任务。投递成功与业务执行完成分别验证，涉及事务的投递时机遵循[数据库规范](database.md#查询与事务)。
