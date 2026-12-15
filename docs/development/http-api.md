# HTTP API

文中的项目路径均相对于仓库根目录。

- HTTP 接口使用 `GET` 和 `POST`。新增接口、字段或调整路由时，修改所属项目 `api/` 中的 `.api` 文件，并为请求参数和响应字段注明用途。
- 通过 `.api` 的 `@server` 分组配置路由前缀、JWT 和中间件。仅演示业务流程且已明确采用网关身份参数的接口，在 `.api` 中声明 `X-User-Id` 请求头，由网关注入，并校验其为正整数。按此约定的路由无需额外配置 JWT，服务仍应校验资源归属。
- 使用 goctl 生成 handler、路由和请求响应类型。在所属项目执行 `make api`，或在仓库根目录执行 `make -C apps/client api` 或 `make -C apps/admin api`。通用生成规则维护在 `deploy/goctl/template/`。
- go-zero HTTP 调用链为 `routes → handler → logic`。handler 负责接收请求并调用 logic，业务逻辑放在 logic 层。
- 禁止在 HTTP handler 层（各项目的 `internal/handler/` 及其子目录）手工修改任何文件或新增任何文件，包括路由、辅助文件和测试文件。接口变更通过修改 `.api` 文件后运行 goctl 生成。唯一允许的手工改动是当 logic 确需访问 `http.ResponseWriter` 或 `*http.Request` 时，在对应 handler 中将必要参数传给 logic。

## HTTP API 变更清单

新增或修改接口或字段时，在对应 OpenSpec 变更的 `design.md` 中列出 HTTP 方法、完整路由，以及新增或修改的字段及其备注。路由地址发生变更时，另列旧地址和新地址。

```text
GET /v1/yyy/yyy
<新增或修改> <新增或修改的字段>  <备注>
接口路由变更：/v1/xxx/xxx -> /v1/yyy/yyy
```
