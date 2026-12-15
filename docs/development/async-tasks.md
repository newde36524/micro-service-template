# 异步任务与定时调度

文中的项目路径均相对于仓库根目录。

- 按模块在 `apps/job/jobtype/<模块>/` 定义唯一任务 Key、参数类型和任务构造函数。投递方复用这些定义。
- 按模块在 `apps/job/internal/logic/<模块>/` 实现带 `ProcessTask` 方法的处理器，并在 `apps/job/internal/logic/routes.go` 通过 `mux.Handle(任务 Key, 处理器构造函数(...))` 逐项注册。处理失败时返回相应错误，由 Asynq 按任务配置重试。会被重试的业务写入按幂等方式处理。
- 业务方通过 `svc.ServiceContext` 中初始化的 `producerSrv` 投递任务，也可将其作为依赖注入负责投递的结构体。
- 定时任务的触发规则按模块放在 `apps/scheduler/internal/cron/<模块>/`，由 `apps/scheduler/internal/logic/register.go` 汇总注册。带参数的任务复用对应模块的任务构造函数。
- Asynq 任务表达待执行的动作。领域事件表达已发生的业务事实，由订阅方决定如何响应。开发 Compose 提供 Kafka，业务接入时仍需实现生产和消费。需要多个服务独立响应同一业务变化时，在对应功能中定义事件契约，并处理重复投递。
