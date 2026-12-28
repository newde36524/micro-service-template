# Go 开发与验证

## 分层与依赖

- 多个后端项目共用的业务逻辑应封装为 RPC，由调用方通过 RPC 使用。
- 业务逻辑放在各项目的 `internal/logic`。HTTP handler 和 RPC server 负责接收请求并调用对应的 logic。
- Redis、Asynq、RPC 客户端和 model 等依赖在各项目的 `svc.ServiceContext` 中定义和初始化。logic 通过 `ServiceContext` 使用这些依赖，RPC 调用传递当前请求或任务的 `context.Context`。
- 跨项目通用工具放在根目录 `common/`。数据库 model 放在 `internal/model/`，通过 `internal/models.go` 中的 `Models` 集合初始化。
- HTTP 响应和业务错误沿用 `common/response`、`common/xerr` 及现有 goctl 模板。

## 业务逻辑

- 优先使用提前返回处理不满足条件的情况，避免 `if / else if / else` 链。
- 封装并复用重复逻辑，包括工具函数和公共 SQL 查询条件。
- Redis key 必须设置有效期。确需使用永久 key 时，先评估必要性。
- 采用 DDD 时，业务用例在 `internal/logic` 中实现，无需额外定义业务 service。

## 注释

- 新增或修改的常量、变量、字段、函数和方法要注明用途。函数和方法注释应覆盖各参数的来源或约束、正常返回值的含义和错误条件。接口和数据库字段应注明单位、枚举值和可空语义（适用时）。注释放在源定义或手写代码中，通过生成工具同步到生成文件。

## 验证

- 修改接口或 RPC 定义后，运行对应的 `make api`，检查生成结果与预期一致。
- 每个功能必须新增或补充测试用例，枚举并覆盖所有边界情况。单元测试文件（`*_test.go`）与被测代码放在同一目录。HTTP handler 层禁止新增或修改测试文件。
- 单元测试只在内存中校验输入输出数据、状态变化和错误结果，禁止监听真实网络端口，包括本机回环地址和系统分配的临时端口。需要模拟网络通信时，可使用 `bytes.Buffer`、`net.Pipe()` 或模拟连接对象。
- Go 代码先用 `gofmt` 格式化改动的手写文件，再对受影响的项目及调用方运行 `go test`。例如 sys RPC 变更可运行 `go test ./apps/sys/... ./apps/client/... ./apps/admin/... ./apps/job/... ./apps/iot/...`。
- 在仓库根目录执行 `make lint`，使用 `golangci-lint run ./... --fix` 检查 Go 代码并自动修复可修复的问题。运行前确保 `golangci-lint` 已安装并位于 `PATH`，运行后检查自动修复产生的差异。

若 lint 自动修复了代码，重新测试受影响的包。交付时说明实际验证结果及未验证项。
