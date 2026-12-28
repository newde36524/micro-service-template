# 用户端 HTTP API

[client.go](client.go) 默认读取 [client-api.yaml](etc/client-api.yaml)，在 9002 提供 HTTP 服务。[ServiceContext](internal/svc/servicecontext.go) 初始化 Redis、数据库模型、Asynq 生产者以及 DemoRPC 和 Listener 客户端。

## 启动与验证

先按[本地开发环境](../../docs/development/local-dev.md)启动 Redis。涉及数据库的功能还需检查 `DB.DataSource` 和 `Cache`。从仓库根目录运行以下命令。

```sh
(cd apps/client && go run .)
```

在另一个终端执行。第二条请求需要先启动 [sys](../sys/readme.md)。

```sh
curl -fsS http://127.0.0.1:9002/v1/helloworld
curl -fsS 'http://127.0.0.1:9002/v1/demo/ping?ping=hello'
```

## 当前接口

| 方法和路径 | 行为 |
| --- | --- |
| `GET /v1/helloworld` | 本地返回 hello world |
| `GET /v1/demo/ping` | 将查询参数 `ping` 传给 DemoRPC.Ping |
| `POST /v1/user/login` | 接收 `username` 和 `password`，用[演示账号逻辑](internal/logic/user/loginlogic.go)签发 JWT，返回 token 和到期时间 |
| `GET /v1/user/info` | 使用 Authorization Bearer 令牌，读取 JWT 中的用户信息 |
| `POST /v1/device/send` | 通过 Listener.SendData 向在线设备提交 UTF-8 文本 |

[现有路由](internal/handler/routes.go) 仅给用户信息接口挂载 JWT。登录使用固定演示凭据，设备下发接口未配置 JWT，部署到非本地环境前需另行落实身份和权限校验。

## 向在线设备下发文本

先启动 [listener 并注册设备](../listener/README.md#使用测试客户端)，保持 `device_01` 在线。

```sh
curl -fsS http://127.0.0.1:9002/v1/device/send \
  -H 'Content-Type: application/json' \
  -d '{"deviceId":"device_01","data":"ON"}'
```

`accepted=true` 表示服务端受理了异步写入。请在设备客户端确认实际收到 `ON`。设备 ID 和正文限制见 [device.api](api/device.api)。

## 修改接口

从 [client.api](api/client.api) 的导入列表找到对应定义。修改后在根目录执行 `make -C apps/client api`，业务代码写在 [internal/logic](internal/logic/)，遵循 [HTTP API 规范](../../docs/development/http-api.md)。
