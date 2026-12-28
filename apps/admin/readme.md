# 管理端 HTTP API

[admin.go](admin.go) 默认读取 [admin-api.yaml](etc/admin-api.yaml)，HTTP 端口为 9001。请先启动 Redis 和 [sys](../sys/readme.md)，核对 [ServiceContext](internal/svc/servicecontext.go) 使用的 `Cache`、`DB.DataSource` 与 `SysRpc.Target`。

## 启动前补齐 JWT 配置

[配置结构](internal/config/config.go) 要求 `Auth`，仓库中的默认 YAML 缺少这一段。将默认文件复制到仓库外的本地路径，例如 `$HOME/.config/micro-service-template/admin-api.yaml`，在副本顶层补充以下字段。将占位值替换为本地签发端使用的独立密钥，过期时间单位为秒。

```yaml
Auth:
  AccessSecret: "替换为本地签名密钥"
  AccessExpire: 86400
```

从仓库根目录启动。

```sh
(cd apps/admin && go run . -f "$HOME/.config/micro-service-template/admin-api.yaml")
```

## 路由与实现状态

[路由](internal/handler/routes.go) 均使用 JWT 和 [AdminAuth](internal/middleware/adminauthmiddleware.go)。AdminAuth 当前直接放行，未实现额外管理权限判断。此应用没有提供登录路由。

| 方法 | 路径 | 当前行为 |
| --- | --- | --- |
| POST | `/v1/demo/ping` | 调用 DemoRPC.Ping，回显 JSON 中的 ping |
| POST | `/v1/user/add`、`/v1/user/update`、`/v1/user/del` | 已生成接口骨架，未实现用户写入 |
| GET | `/v1/user/info`、`/v1/user/list` | 已生成接口骨架，未实现用户查询 |

已有匹配本地配置的有效管理端 JWT 时，可通过环境变量 `ADMIN_TOKEN` 传入并验证 RPC 调用。

```sh
curl -fsS http://127.0.0.1:9001/v1/demo/ping \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H 'Content-Type: application/json' -d '{"ping":"hello"}'
```

修改 [API 入口](api/admin.api) 或 [接口定义](api/demo.api) 后，在根目录执行 `make -C apps/admin api`，并检查 [logic](internal/logic/demo/) 和[生成结果](../../docs/development/http-api.md)。
