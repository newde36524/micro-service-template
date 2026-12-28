# 项目开发规范

## 通用规则

- 需求迭代使用 OpenSpec 的 `spec-driven` 工作流，方案经用户确认后再实施。仅咨询、评审或修改文档时按请求直接处理。
- 仅在用户明确授权后执行 `git commit`。
- 保持根目录及各子项目的 Makefile 原有逻辑。仅在确认 Makefile 中的命令调用有误时，才可对出错的调用做最小修改。若是执行 `make` 时的参数或工作目录有误，应纠正调用方式。
- 纯文档改动检查链接、示例和格式。配置或技能改动验证实际加载结果。交付时说明验证结果及未验证项。

## 按需阅读

仅阅读当前任务命中的文档。拟定设计或修改实现、配置、测试前，检查所有受影响的项目，包括调用方和投递方。跨领域时合并阅读，范围变化时补读。

| 任务 | 必读文档 |
| --- | --- |
| 需求澄清、提案、实施、验收或归档 | [OpenSpec 工作流](docs/development/openspec.md) |
| 设计、编写、评审或测试 Go 代码，包括接口源定义和代码生成 | [Go 分层、注释与验证](docs/development/go.md) |
| 涉及 HTTP 接口契约、路由、鉴权、中间件、handler 或 goctl HTTP 生成 | [HTTP API](docs/development/http-api.md) |
| 涉及 gRPC 服务定义、注册、服务发现、客户端调用或 protobuf 生成 | [RPC](docs/development/rpc.md) |
| 涉及 Asynq 任务定义、投递、执行、重试或定时调度 | [异步任务与定时调度](docs/development/async-tasks.md) |
| 涉及 Kafka 消息契约、生产、消费、提交进度或失败重试 | [Kafka 设备上行消息](docs/development/kafka.md) |
| 涉及表结构、字段、索引、Atlas 迁移、model、数据库查询、事务或外部副作用的执行时机 | [数据库、迁移与 Model](docs/development/database.md) |
| 启动或排查本地基础依赖、可观测性组件 | [本地开发环境](docs/development/local-dev.md) |
| 拟写提交消息或执行 Git 提交 | [Git 提交规范](docs/development/git-commit.md) |

## 项目职责

| 项目 | 职责 |
| --- | --- |
| [`apps/client`](apps/client/readme.md) | 用户端 HTTP API |
| [`apps/admin`](apps/admin/readme.md) | 管理端 HTTP API |
| [`apps/listener`](apps/listener/README.md) | 管理设备 TCP 长连接、注册与心跳，投递 Kafka 上行消息，通过 gRPC 提供消息下发服务 |
| [`apps/iot`](apps/iot/README.md) | 消费设备上行消息，通过 gRPC 调用 `sys` 打印原始键值 |
| [`apps/sys`](apps/sys/readme.md) | 内部 gRPC 服务，承载多个 RPC service |
| [`apps/job`](apps/job/README.md) | 注册并执行 Asynq 异步任务，包括定时触发的任务 |
| [`apps/scheduler`](apps/scheduler/readme.md) | 按计划投递 Asynq 任务，由 `job` 执行 |
