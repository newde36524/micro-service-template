# 公共组件

按使用场景查找共享包。应用特有的配置、连接和客户端由各自的 `internal/svc` 负责组装。

| 场景 | 包与入口 | 使用说明 |
| --- | --- | --- |
| TCP 事件处理 | [netserver](netserver/README.md) | 连接管理、空闲超时、指标、追踪及 KafkaHandler |
| 设备参数 | [device](device/validate.go) | `ValidID` 校验设备 ID，`ValidData` 校验下发文本 |
| HTTP 响应 | [response](response/response.go)、[xerr](xerr/) | 统一响应体、业务错误与错误码 |
| 队列任务 | [producer](producer/producer.go) | `Publish` 与 `DelayedPublish` 投递 Asynq 任务，使用方法见[异步任务规范](../docs/development/async-tasks.md) |
| Redis 锁与限流 | [lock](lock/redislock.go)、[limit](limit/limit.go) | `TryLock`、`Unlock` 和频率限制 `Access` |
| 数据访问 | [sqlxutil](sqlxutil/utils.go)、[wrap](wrap/error.go) | SQL 查询辅助、MySQL 错误处理和 JSON 包装 |
| 集合处理 | [slicex](slicex/) | 切片操作、树构造和节点查询 |
| 通用常量 | [globalkey](globalkey/globalkey.go) | 删除状态标识 |

注意，当前 `WithExpireSecond` 更新包装对象的字段，`TryLock` 直接调用底层 `AcquireCtx`。代码没有向底层锁传递该字段，不能据此推断实际租期。
