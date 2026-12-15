# 项目开发规范

## 项目职责

| 项目 | 职责 |
| --- | --- |
| `apps/client` | 用户端 HTTP API |
| `apps/admin` | 管理端 HTTP API |
| `apps/sys` | 内部 gRPC 服务，承载多个 RPC service |
| `apps/job` | 注册并执行 Asynq 异步任务，包括定时触发的任务 |
| `apps/scheduler` | 按计划投递 Asynq 任务，由 `job` 执行 |

## 需求迭代与设计

项目使用 OpenSpec 的 `spec-driven` 工作流管理需求迭代。首次接入时在仓库根目录运行 `openspec init`，选择当前使用的 AI 工具。[OpenSpec 官方入门指南](https://github.com/Fission-AI/OpenSpec/blob/main/docs/getting-started.md)

| 路径（相对于仓库根目录） | 用途 |
| --- | --- |
| `openspec/specs/<capability>/spec.md` | 按业务能力维护已归档的需求与验收场景 |
| `openspec/changes/<change-id>/proposal.md` | 说明变更动机、范围和受影响的能力 |
| `openspec/changes/<change-id>/specs/<capability>/spec.md` | 按 OpenSpec 模板记录需求增量及可验证的场景 |
| `openspec/changes/<change-id>/design.md` | 说明相对于现有实现的变化、技术方案和影响 |
| `openspec/changes/<change-id>/tasks.md` | 跟踪实现、测试和验证任务 |
| `openspec/changes/archive/` | 保存已完成变更的提案、设计、需求增量和任务记录 |

1. **提案。** 阅读相关主规范、进行中的变更及现有实现。复用对应的进行中变更，或为新变更创建独立目录。编写提案、需求增量、设计和任务清单，运行 `openspec validate <change-id> --strict`，并提交方案供用户确认。获得用户确认后再修改代码。
2. **实施。** 按已确认的方案完成任务，实际完成后勾选 `tasks.md` 对应条目。需求或设计有实质变化时，先更新相关产物，经用户确认后再实施变化部分。
3. **验证与归档。** 按增量规范逐项核对验收场景，执行本文件的项目验证步骤，并再次运行 `openspec validate <change-id> --strict`。任务完成且验证通过后，使用 OpenSpec 的归档流程将需求增量合入主规范，并把变更目录移入归档。

后续需求统一维护在 OpenSpec。涉及已有 `docs/domain/` 文档时，在首次迭代该能力时参考旧文档并核对现有实现，将此次变更所需的现行行为补录到主规范。

`design.md` 应明确 HTTP API 是否涉及接口、路由或字段变更，数据库是否涉及表、字段或索引变更。涉及迁移或兼容性时，应说明处理方式。多个后端项目共用的业务逻辑应封装为 RPC，由调用方通过 RPC 使用。

### 注释

- 新增或修改的常量、变量、字段、函数和方法要注明用途。函数和方法注释应覆盖各参数的来源或约束、正常返回值的含义和错误条件。接口和数据库字段应注明单位、枚举值和可空语义（适用时）。注释放在源定义或手写代码中，通过生成工具同步到生成文件。

### HTTP API 变更清单

新增或修改接口或字段时，在对应 OpenSpec 变更的 `design.md` 中列出 HTTP 方法、完整路由，以及新增或修改的字段及其备注。路由地址发生变更时，另列旧地址和新地址。

```text
GET /v1/yyy/yyy
<新增或修改> <新增或修改的字段>  <备注>
接口路由变更：/v1/xxx/xxx -> /v1/yyy/yyy
```

## Git 提交

- 仅在用户明确授权后执行 `git commit`。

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

## HTTP API

- HTTP 接口使用 `GET` 和 `POST`。新增接口、字段或调整路由时，修改所属项目 `api/` 中的 `.api` 文件，并为请求参数和响应字段注明用途。
- 通过 `.api` 的 `@server` 分组配置路由前缀、JWT 和中间件。仅演示业务流程且已明确采用网关身份参数的接口，在 `.api` 中声明 `X-User-Id` 请求头，由网关注入，并校验其为正整数。按此约定的路由无需额外配置 JWT，服务仍应校验资源归属。
- 使用 goctl 生成 handler、路由和请求响应类型。在所属项目执行 `make api`，或在仓库根目录执行 `make -C apps/client api` 或 `make -C apps/admin api`。通用生成规则维护在 `deploy/goctl/template/`。
- go-zero HTTP 调用链为 `routes → handler → logic`。handler 负责接收请求并调用 logic，业务逻辑放在 logic 层。
- 禁止在 HTTP handler 层（各项目的 `internal/handler/` 及其子目录）手工修改任何文件或新增任何文件，包括路由、辅助文件和测试文件。接口变更通过修改 `.api` 文件后运行 goctl 生成。唯一允许的手工改动是当 logic 确需访问 `http.ResponseWriter` 或 `*http.Request` 时，在对应 handler 中将必要参数传给 logic。

## RPC

- RPC 服务定义在 `apps/sys/proto/`。在仓库根目录执行 `make -C apps/sys api`，逐个处理目录中的 `.proto` 文件。
- `go_package` 使用 `micro-service-template/apps/sys/pb/<包名>`，生成路径与包名对应，例如 `demo.proto` 生成到 `apps/sys/pb/demo/`。
- 新增 `service` 后，在 `apps/sys/sys.go` 的 gRPC 初始化回调中调用对应的 `Register…Server`。`make api` 使用 goctl 的 `--client-only` 生成 protobuf 和客户端。在 `internal/server/<service>/` 维护调用 logic 的薄适配器，所有服务共用 `sys.go` 启动入口。注册示例见 [sys 项目说明](apps/sys/readme.md)。
- 调用方在自己的 `ServiceContext` 中初始化 zrpc 客户端，并使用 `apps/sys/client/` 下生成的服务封装。当前配置通过 `SysRPC.Target` 直连 `sys`。启用 etcd 服务发现时，服务端和调用方使用相同的注册键。
- 修改已有 RPC 时，保留现有 protobuf 字段编号和 gRPC 服务路径，除非任务明确要求调整接口契约。生成代码通过修改 proto 后重新生成。

## 异步任务与定时调度

- 按模块在 `apps/job/jobtype/<模块>/` 定义唯一任务 Key、参数类型和任务构造函数。投递方复用这些定义。
- 按模块在 `apps/job/internal/logic/<模块>/` 实现带 `ProcessTask` 方法的处理器，并在 `apps/job/internal/logic/routes.go` 通过 `mux.Handle(任务 Key, 处理器构造函数(...))` 逐项注册。处理失败时返回相应错误，由 Asynq 按任务配置重试。会被重试的业务写入按幂等方式处理。
- 业务方通过 `svc.ServiceContext` 中初始化的 `producerSrv` 投递任务，也可将其作为依赖注入负责投递的结构体。
- 定时任务的触发规则按模块放在 `apps/scheduler/internal/cron/<模块>/`，由 `apps/scheduler/internal/logic/register.go` 汇总注册。带参数的任务复用对应模块的任务构造函数。
- Asynq 任务表达待执行的动作。领域事件表达已发生的业务事实，由订阅方决定如何响应。开发 Compose 提供 Kafka，业务接入时仍需实现生产和消费。需要多个服务独立响应同一业务变化时，在对应功能中定义事件契约，并处理重复投递。

## 数据库、迁移与 Model

- 表结构 SQL 放在 `atlas/tables/`。新增表时，在 `atlas/schema.sql` 添加对应的导入语句，例如 `-- atlas:import tables/demo_user.sql`。
- 每张表每个字段都必须设置备注（`COMMENT`），并包含以下基础字段。

  ```sql
  CREATE TABLE `demo_user` (
    `id` bigint(20) NOT NULL AUTO_INCREMENT,
    `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `del_state` bigint(20) NOT NULL DEFAULT '0' COMMENT '删除状态：0-未删除，非零-已删除',
    `delete_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '删除时间',
    PRIMARY KEY (`id`)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='demo用户表';
  ```

- 重命名字段或索引时，在对应定义的上一行添加 `-- atlas:renamed_from <oldname>`，例如：

  ```sql
  -- atlas:renamed_from name
  `nick_name` varchar(255) NOT NULL DEFAULT '' COMMENT '用户名称',
  ```

- 在仓库根目录直接执行 `make migrate-diff`，以已初始化的本地开发数据库为基线生成迁移，检查 SQL 和 `atlas.sum` 的变更，禁止修改生成的迁移文件和文件名称。
- 在仓库根目录执行 `make model TABLE=<表名>` 生成 model，并按需更新 `internal/models.go` 中的字段和初始化。禁止手动修改 `*_gen.go`。
- 自定义数据库读写方法放在对应数据表的 `<表名>model.go`。跨表事务可以共用事务入口，各表的 SQL 由对应 model 文件维护。
- 业务代码通过 `svcCtx.Models.XXXModel` 调用所有数据库操作，包括事务内的读写。

### 查询与事务

- 禁止在循环中调用数据库。涉及多个数据源时，批量查询后按关联键构建 map，在内存中匹配。
- 单条查询最多 JOIN 两张表，并由小表驱动大表。需要关联更多表时，优先评估通过冗余字段减少关联。
- 查询应至少命中一个二级索引，尽量避免全表扫描。对每条新增或修改的查询生成实际 SQL 并执行 `EXPLAIN`，检查索引命中情况。
- 多表数据库操作必须使用同一个事务，任一操作失败时统一回滚。数据库操作以外的副作用应以**异步任务**的方式投递并在事务外执行。
- 业务写入的幂等性由数据库唯一索引兜底。涉及唯一索引的记录使用 `del_state = <主键 ID>` 实现软删除，字段类型必须能容纳主键值。
- 保持 model 层简单，提供可供调用方组合的查询能力。

## 验证

- 修改接口或 RPC 定义后，运行对应的 `make api`，检查生成结果与预期一致。
- 每个功能必须新增或补充测试用例，枚举并覆盖所有边界情况。单元测试文件（`*_test.go`）与被测代码放在同一目录。HTTP handler 层禁止新增或修改测试文件。
- Go 代码先用 `gofmt` 格式化改动的手写文件，再对受影响的项目及调用方运行 `go test`。例如 RPC 变更可运行 `go test ./apps/sys/... ./apps/client/... ./apps/admin/... ./apps/job/...`。
- 在仓库根目录执行 `make lint`，使用 `golangci-lint run ./... --fix` 检查 Go 代码并自动修复可修复的问题。运行前确保 `golangci-lint` 已安装并位于 `PATH`，运行后检查自动修复产生的差异。

## 本地开发环境

- 本地基础依赖配置在 `deploy/docker-compose/docker-compose.yml`，可通过根目录的 `make docker_base_dev` 启动。
- 本地可观测性组件配置在 `deploy/docker-compose/docker-compose.grafana.yml`。在根目录执行 `make docker_grafana`，启动 Grafana、Prometheus、Tempo、Loki 和 Alloy，用于查看指标、链路追踪和日志。
