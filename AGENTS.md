# 项目开发规范

## 项目职责

| 项目               | 职责                                          |
| ------------------ | --------------------------------------------- |
| `apps/client`    | 用户端 HTTP API                               |
| `apps/admin`     | 管理端 HTTP API                               |
| `apps/sys`       | 内部 gRPC 服务，承载多个 RPC service          |
| `apps/job`       | 注册并执行 Asynq 异步任务，包括定时触发的任务 |
| `apps/scheduler` | 按计划投递 Asynq 任务，由 `job` 执行        |

## 需求迭代与设计

项目使用 OpenSpec 的 `spec-driven` 工作流管理需求迭代。首次接入时在仓库根目录运行 `openspec init`，选择当前使用的 AI 工具。[OpenSpec 官方入门指南](https://github.com/Fission-AI/OpenSpec/blob/main/docs/getting-started.md)

| 路径（相对于仓库根目录）                                    | 用途                                           |
| ----------------------------------------------------------- | ---------------------------------------------- |
| `openspec/specs/<capability>/spec.md`                     | 按业务能力维护已归档的需求与验收场景           |
| `openspec/changes/<change-id>/proposal.md`                | 说明变更动机、范围和受影响的能力               |
| `openspec/changes/<change-id>/specs/<capability>/spec.md` | 按 OpenSpec 模板记录需求增量及可验证的场景     |
| `openspec/changes/<change-id>/design.md`                  | 说明相对于现有实现的变化、技术方案和影响       |
| `openspec/changes/<change-id>/tasks.md`                   | 跟踪实现、测试和验证任务                       |
| `openspec/changes/archive/`                               | 保存已完成变更的提案、设计、需求增量和任务记录 |

1. **提案。** 阅读相关主规范、进行中的变更及现有实现。复用对应的进行中变更，或为新变更创建独立目录。编写提案、需求增量、设计和任务清单，运行 `openspec validate <change-id> --strict`，并提交方案供用户确认。获得用户确认后再修改代码。
2. **实施。** 按已确认的方案完成任务，实际完成后勾选 `tasks.md` 对应条目。需求或设计有实质变化时，先更新相关产物，经用户确认后再实施变化部分。
3. **验证与归档。** 按增量规范逐项核对验收场景，执行本文件的项目验证步骤，并再次运行 `openspec validate <change-id> --strict`。任务完成且验证通过后，使用 OpenSpec 的归档流程将需求增量合入主规范，并把变更目录移入归档。

`design.md` 应明确 HTTP API 是否涉及接口、路由或字段变更，数据库是否涉及表、字段或索引变更。涉及迁移或兼容性时，应说明处理方式。多个后端项目共用的业务逻辑应封装为 RPC，由调用方通过 RPC 使用。

### 注释

- 新增或修改的常量、变量、字段、函数和方法要注明用途。函数和方法注释应覆盖各参数的来源或约束、正常返回值的含义和错误条件。接口和数据库字段应注明单位、枚举值和可空语义（适用时）。注释放在源定义或手写代码中，通过生成工具同步到生成文件。

## Git 提交

- 仅在用户明确授权后执行 `git commit`。
- Git 提交消息使用 <type></type>[optional scope]: <description></description>。

## 分层与依赖

- 业务逻辑放在各项目的 `internal/logic`。HTTP handler 和 RPC server 负责接收请求并调用对应的 logic。
- Redis、Asynq、RPC 客户端和 model 等依赖在各项目的 `svc.ServiceContext` 中定义和初始化。logic 通过 `ServiceContext` 使用这些依赖，RPC 调用传递当前请求或任务的 `context.Context`。
- 跨项目通用工具放在根目录 `common/`。数据库 model 放在 `internal/model/`，通过 `internal/models.go` 中的 `Models` 集合初始化。
- HTTP 响应和业务错误沿用 `common/response`、`common/xerr` 及现有 goctl 模板。

## 业务逻辑

- 优先使用提前返回处理不满足条件的情况，避免 `if / else if / else` 链。
- 封装并复用重复逻辑，包括工具函数和公共 SQL 查询条件。
- Redis key 必须设置有效期。确需使用永久 key 时，先评估必要性。
- 采用 DDD 时，业务用例在 `internal/logic` 中实现，无需额外定义业务 service。

## 专题规范

在拟定设计或修改实现、配置、测试之前，根据本次变更涉及的内容阅读对应文档。跨多个领域时，阅读所有适用文档，包括调用方和投递方涉及的规范。

| 何时阅读                                                           | 专题文档                                             |
| ------------------------------------------------------------------ | ---------------------------------------------------- |
| 涉及 HTTP 接口契约、路由、鉴权、中间件、handler 或 goctl HTTP 生成 | [HTTP API](docs/development/http-api.md)              |
| 涉及 gRPC 服务定义、注册、服务发现、客户端调用或 protobuf 生成     | [RPC](docs/development/rpc.md)                        |
| 涉及 Asynq 任务定义、投递、执行、重试、定时调度或 Kafka 领域事件   | [异步任务与定时调度](docs/development/async-tasks.md) |
| 涉及表结构、字段、索引、Atlas 迁移、model、数据库查询或事务        | [数据库、迁移与 Model](docs/development/database.md)  |

## 验证

- 修改接口或 RPC 定义后，运行对应的 `make api`，检查生成结果与预期一致。
- 每个功能必须新增或补充测试用例，枚举并覆盖所有边界情况。单元测试文件（`*_test.go`）与被测代码放在同一目录。HTTP handler 层禁止新增或修改测试文件。
- Go 代码先用 `gofmt` 格式化改动的手写文件，再对受影响的项目及调用方运行 `go test`。例如 RPC 变更可运行 `go test ./apps/sys/... ./apps/client/... ./apps/admin/... ./apps/job/...`。
- 在仓库根目录执行 `make lint`，使用 `golangci-lint run ./... --fix` 检查 Go 代码并自动修复可修复的问题。运行前确保 `golangci-lint` 已安装并位于 `PATH`，运行后检查自动修复产生的差异。

## 本地开发环境

- 本地基础依赖配置在 `deploy/docker-compose/docker-compose.yml`，可通过根目录的 `make docker_base_dev` 启动。
- 本地可观测性组件配置在 `deploy/docker-compose/docker-compose.grafana.yml`。在根目录执行 `make docker_grafana`，启动 Grafana、Prometheus、Tempo、Loki 和 Alloy，用于查看指标、链路追踪和日志。
