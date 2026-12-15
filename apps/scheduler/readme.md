## 定时任务

按业务模块在 `internal/cron/<模块>/` 定义定时规则与 Asynq 任务，由 `internal/logic/register.go` 汇总注册。任务 Key 和载荷定义由 `job` 提供，处理器在 `job` 的路由中注册。

订单补偿扫描示例见 [订单定时任务](internal/cron/order/schedule.go)。
