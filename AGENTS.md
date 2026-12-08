# 项目开发规范

## 项目职责

| 项目 | 职责 |
| --- | --- |
| `apps/client` | 用户端 HTTP API |
| `apps/admin` | 管理端 HTTP API |
| `apps/sys` | 内部 gRPC 服务，承载多个 RPC service |
| `apps/job` | 注册并执行 Asynq 异步任务，包括定时触发的任务 |
| `apps/scheduler` | 按计划投递 Asynq 任务，由 `job` 执行 |

## 分层与依赖

- 业务逻辑放在各项目的 `internal/logic`。HTTP handler 和 RPC server 负责接收请求并调用对应的 logic。
- Redis、Asynq、RPC 客户端和 model 等依赖在各项目的 `svc.ServiceContext` 中定义和初始化。logic 通过 `ServiceContext` 使用这些依赖，RPC 调用传递当前请求或任务的 `context.Context`。
- 跨项目通用工具放在根目录 `common/`。数据库 model 放在 `internal/model/`，通过 `internal/models.go` 中的 `Models` 集合初始化。
- HTTP 响应和业务错误沿用 `common/response`、`common/xerr` 及现有 goctl 模板。

## HTTP API

- HTTP 接口使用 `GET` 和 `POST`。新增接口、字段或调整路由时，修改所属项目 `api/` 中的 `.api` 文件。
- 在对应项目目录执行 `make api`。从仓库根目录可执行 `make -C apps/client api` 或 `make -C apps/admin api`。生成后在 logic 层实现业务。
- handler、路由和请求响应类型通过 goctl 生成。logic 确需访问 `http.ResponseWriter` 或 `*http.Request` 时，允许修改对应 handler，将所需参数传给 logic。通用生成规则在 `deploy/goctl/template/` 维护。
- 新增路由时，通过 `.api` 的 `@server` 分组配置路由前缀、JWT 和中间件。

## RPC

- RPC 服务定义在 `apps/sys/proto/`。在仓库根目录执行 `make -C apps/sys api`，逐个处理目录中的 `.proto` 文件。
- `go_package` 使用 `micro-service-template/apps/sys/pb/<包名>`，生成路径与包名对应，例如 `demo.proto` 生成到 `apps/sys/pb/demo/`。
- 新增 `service` 后，在 `apps/sys/sys.go` 的 gRPC 初始化回调中调用对应的 `Register…Server`。goctl 保留已有启动入口。注册示例见 [sys 项目说明](apps/sys/readme.md)。
- 调用方在自己的 `ServiceContext` 中初始化 zrpc 客户端，并使用 `apps/sys/client/` 下生成的服务封装。当前配置通过 `SysRPC.Target` 直连 `sys`。启用 etcd 服务发现时，服务端和调用方使用相同的注册键。
- 修改已有 RPC 时，保留现有 protobuf 字段编号和 gRPC 服务路径，除非任务明确要求调整接口契约。生成代码通过修改 proto 后重新生成。

## 异步任务与定时调度

- 在 `apps/job/jobtype/` 定义唯一任务 Key、参数类型和任务构造函数。投递方复用这些定义。
- 在 `apps/job/internal/logic/` 实现任务处理器，并在 `apps/job/internal/logic/routes.go` 注册。处理失败时返回相应错误，由 Asynq 按任务配置重试。会被重试的业务写入按幂等方式处理。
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
    `del_state` tinyint(4) NOT NULL DEFAULT '0' COMMENT '删除状态：0-未删除 1-已删除',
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

## 验证

- 修改接口或 RPC 定义后，运行对应的 `make api`，检查生成结果与预期一致。
- Go 代码先用 `gofmt` 格式化改动的手写文件，再对受影响的项目及调用方运行 `go test`。例如 RPC 变更可运行 `go test ./apps/sys/... ./apps/client/... ./apps/admin/... ./apps/job/...`。
- 在仓库根目录执行 `make lint`，使用 `golangci-lint run ./... --fix` 检查 Go 代码并自动修复可修复的问题。运行前确保 `golangci-lint` 已安装并位于 `PATH`，运行后检查自动修复产生的差异。
- 本地基础依赖配置在 `deploy/docker-compose/docker-compose.yml`，可通过根目录的 `make docker_base_dev` 启动。
- 本地可观测性组件配置在 `deploy/docker-compose/docker-compose.grafana.yml`。在根目录执行 `make docker_grafana`，启动 Grafana、Prometheus、Tempo、Loki 和 Alloy，用于查看指标、链路追踪和日志。
