# 项目开发规范

## 项目职责

| 项目 | 职责 |
| --- | --- |
| `apps/client` | 用户端 HTTP API |
| `apps/admin` | 管理端 HTTP API |
| `apps/sys` | 内部 gRPC 服务，承载多个 RPC service |
| `apps/job` | 注册并执行 Asynq 异步任务，包括定时触发的任务 |
| `apps/scheduler` | 按计划投递 Asynq 任务，由 `job` 执行 |

## 需求与设计

- 随需求推进持续记录和更新需求文档。先提交设计方案，获得用户确认后再修改代码。
- 设计方案应明确 HTTP API 是否需要新增或调整接口与字段，以及数据库是否需要新增表或调整字段与索引。
- 多个后端项目共用的业务逻辑应封装为 RPC，由调用方通过 RPC 使用。

### 文档归档

所有路径均相对于仓库根目录。

| 文档 | 路径 |
| --- | --- |
| 需求文档 | `docs/domain/<功能模块名称>/<Git 分支名称>/<子模块名称>.md` |
| 实现方案 | `docs/domain/<功能模块名称>/<Git 分支名称>/<子模块名称>-design.md` |

实现方案需要提出本次修改相对于已有的实现作出了哪些变更。

### HTTP API 变更清单

新增或修改接口或字段时，在设计方案中列出 HTTP 方法、完整路由，以及新增或修改的字段及其备注。路由地址发生变更时，另列旧地址和新地址。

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

## HTTP API

- HTTP 接口使用 `GET` 和 `POST`。新增接口、字段或调整路由时，修改所属项目 `api/` 中的 `.api` 文件，并为请求参数和响应字段注明用途。
- 通过 `.api` 的 `@server` 分组配置路由前缀、JWT 和中间件。
- 使用 goctl 生成 handler、路由和请求响应类型。在所属项目执行 `make api`，或在仓库根目录执行 `make -C apps/client api` 或 `make -C apps/admin api`。通用生成规则维护在 `deploy/goctl/template/`。
- go-zero HTTP 调用链为 `routes → handler → logic`。handler 负责接收请求并调用 logic，业务逻辑放在 logic 层。
- 禁止在 HTTP handler 层（各项目的 `internal/handler/` 及其子目录）手工修改任何文件或新增任何文件，包括路由、辅助文件和测试文件。接口变更通过修改 `.api` 文件后运行 goctl 生成。唯一允许的手工改动是当 logic 确需访问 `http.ResponseWriter` 或 `*http.Request` 时，在对应 handler 中将必要参数传给 logic。

## RPC

- RPC 服务定义在 `apps/sys/proto/`。在仓库根目录执行 `make -C apps/sys api`，逐个处理目录中的 `.proto` 文件。
- `go_package` 使用 `micro-service-template/apps/sys/pb/<包名>`，生成路径与包名对应，例如 `demo.proto` 生成到 `apps/sys/pb/demo/`。
- 新增 `service` 后，在 `apps/sys/sys.go` 的 gRPC 初始化回调中调用对应的 `Register…Server`。goctl 保留已有启动入口。注册示例见 [sys 项目说明](apps/sys/readme.md)。
- 调用方在自己的 `ServiceContext` 中初始化 zrpc 客户端，并使用 `apps/sys/client/` 下生成的服务封装。当前配置通过 `SysRPC.Target` 直连 `sys`。启用 etcd 服务发现时，服务端和调用方使用相同的注册键。
- 修改已有 RPC 时，保留现有 protobuf 字段编号和 gRPC 服务路径，除非任务明确要求调整接口契约。生成代码通过修改 proto 后重新生成。

## 异步任务与定时调度

- 在 `apps/job/jobtype/` 定义唯一任务 Key、参数类型和任务构造函数。投递方复用这些定义。
- 在 `apps/job/internal/logic/` 实现任务处理器，并在 `apps/job/internal/logic/routes.go` 注册。处理失败时返回相应错误，由 Asynq 按任务配置重试。会被重试的业务写入按幂等方式处理。
- 业务方通过 `svc.ServiceContext` 中初始化的 `producerSrv` 投递任务，也可将其作为依赖注入负责投递的结构体。
- 定时任务在 `apps/scheduler/internal/config/config.go` 的 `LoadCronConf` 中配置触发规则和任务 Key。当前调度入口按 Key 投递空载荷任务。有参数的定时任务需要同时接入参数构造。
- Asynq 任务表达待执行的动作。领域事件表达已发生的业务事实，由订阅方决定如何响应。开发 Compose 提供 Kafka，业务接入时仍需实现生产和消费。需要多个服务独立响应同一业务变化时，在对应功能中定义事件契约，并处理重复投递。

## 数据库、迁移与 Model

- 表结构 SQL 放在 `atlas/tables/`。新增表时，在 `atlas/schema.sql` 添加对应的导入语句，例如 `-- atlas:import tables/demo_user.sql`。
- 每张表必须包含指定的基础字段，例如：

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

- 在仓库根目录执行 `make migrate-diff` 生成迁移，检查 SQL 和 `atlas.sum` 的变更。禁止手动修改生成的迁移文件。
- 在仓库根目录执行 `make model TABLE=<表名>` 生成 model，并按需更新 `internal/models.go` 中的字段和初始化。禁止手动修改 `*_gen.go`。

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
