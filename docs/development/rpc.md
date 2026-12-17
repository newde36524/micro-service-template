# RPC

文中的项目路径均相对于仓库根目录。

- RPC 服务定义在 `apps/sys/proto/`。在仓库根目录执行 `make -C apps/sys api`，逐个处理目录中的 `.proto` 文件。
- `go_package` 使用 `micro-service-template/apps/sys/pb/<包名>`，生成路径与包名对应，例如 `demo.proto` 生成到 `apps/sys/pb/demo/`。
- 新增 `service` 后，在 `apps/sys/sys.go` 的 gRPC 初始化回调中调用对应的 `Register…Server`。`make api` 使用 goctl 的 `--client-only` 生成 protobuf 和客户端。在 `internal/server/<service>/` 维护调用 logic 的薄适配器，所有服务共用 `sys.go` 启动入口。注册示例见 [sys 项目说明](../../apps/sys/readme.md)。
- 调用方在自己的 `ServiceContext` 中初始化 zrpc 客户端，并使用 `apps/sys/client/` 下生成的服务封装。当前配置通过 `SysRPC.Target` 直连 `sys`。启用 etcd 服务发现时，服务端和调用方使用相同的注册键。
- 修改已有 RPC 时，保留现有 protobuf 字段编号和 gRPC 服务路径，除非任务明确要求调整接口契约。生成代码通过修改 proto 后重新生成。
