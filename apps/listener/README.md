# Listener TCP 服务

`listener` 基于 `gnet` 构建事件驱动的 TCP 服务。通用连接管理由 [netserver](../../common/netserver/) 提供，设备协议解析、注册和心跳应答由 [PacketHandler](internal/handler/packet.go) 处理。服务端还通过 [SendData RPC](internal/logic/listener/senddatalogic.go) 向在线设备下发数据。

## 中间件如何执行

`netserver` 为每类事件维护一条独立的处理链。中间件可以实现一个或多个[事件接口](../../common/netserver/handler.go)。事件触发时，只有实现了对应接口的中间件才会按注册顺序执行。

| 事件接口       | 方法签名                               | 触发时机                       |
| -------------- | -------------------------------------- | ------------------------------ |
| `OnBoot`     | `OnBoot(*netserver.BaseContext)`     | 服务启动                       |
| `OnOpen`     | `OnOpen(*netserver.ConnContext)`     | 客户端建立连接                 |
| `OnTraffic`  | `OnTraffic(*netserver.ConnContext)`  | 收到上行数据，可能是半帧或多帧 |
| `OnClose`    | `OnClose(*netserver.ConnContext)`    | 客户端或服务端关闭连接         |
| `OnTick`     | `OnTick(*netserver.BaseContext)`     | 周期性触发，默认间隔为 2 秒    |
| `OnShutdown` | `OnShutdown(*netserver.BaseContext)` | 服务停止                       |

[事件引擎](../../common/netserver/engine.go) 默认依次注册异常恢复、连接管理和空闲超时检测三个中间件。Listener 在 [NewServiceContext](internal/svc/servicecontext.go) 中追加指标和设备协议处理器。

```go
packets := handler.NewPacketHandler()
online, recv := tcpMetrics()
server := netserver.New(c.NetServer).Regist(online, recv, packets)
```

以 `OnTraffic` 为例，异常恢复处理器先设置 panic 恢复逻辑，超时处理器刷新空闲计时，收包指标处理器调用 `ctx.Next()` 交给 `PacketHandler` 拆帧。拆帧结束后，指标处理器再统计本次收到的完整帧数。在线连接数处理器只处理建连和断开事件，因此不参与这条链。

## 添加自定义中间件

每个中间件只负责一项工作，按需实现事件接口。例如，要记录客户端建连信息，可以在 `internal/handler` 中新增以下处理器。

```go
package handler

import (
	"micro-service-template/common/netserver"

	"github.com/zeromicro/go-zero/core/logx"
)

// OpenLogger 记录新连接的编号和客户端地址。
type OpenLogger struct{}

// OnOpen 读取建连时保存的地址，记录日志后继续执行后续处理器。
func (OpenLogger) OnOpen(ctx *netserver.ConnContext) {
	logx.Infof("客户端已连接 id=%d remote=%s", ctx.State().ID(), ctx.RemoteAddr())
	ctx.Next()
}
```

在 `NewServiceContext` 中将原来的注册语句替换为以下代码，保留已有的指标和协议处理器。

```go
server := netserver.New(c.NetServer).Regist(online, recv, handler.OpenLogger{}, packets)
```

- 调用 `ctx.Next()` 将当前事件交给下一个处理器。调用返回后，可以继续执行统计等收尾逻辑。
- 不调用 `ctx.Next()` 就返回会跳过后续处理器，这个操作本身不会关闭连接。
- 在 `OnOpen` 或 `OnTraffic` 中需要断开连接时，调用 `ctx.Terminate()` 后返回，由事件循环关闭连接。

## 使用测试客户端

[tcpclient](cmd/tcpclient/main.go) 模拟一台设备，自动注册、发送心跳并打印服务端下发的文本。以下命令均在仓库根目录执行。

在第一个终端启动 Listener。若服务已运行，直接启动客户端即可。

```sh
go run ./apps/listener -f apps/listener/etc/listener.yaml
```

在第二个终端启动测试客户端。

```sh
go run ./apps/listener/cmd/tcpclient -addr 127.0.0.1:12001 -id device_01
```

| 参数      | 默认值              | 说明                                                                                                               |
| --------- | ------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `-addr` | `127.0.0.1:12001` | 设备连接的 TCP 地址，端口对应[服务配置](etc/listener.yaml)中的 `NetServer.ListenOn`。默认的 `18081` 是 RPC 端口 |
| `-id`   | `zsk999`          | 设备 ID，区分大小写，长度为 1～64 个字符，仅允许英文字母、数字、下划线和短横线                                     |

看到 `[注册]` 表示服务端已确认设备 ID。随后客户端每 3 秒发送一次心跳。若通过 `SendData` 向 `device_01` 发送文本 `ON`，客户端会打印最后一行。以下示例省略了时间戳。

```text
[连接] 127.0.0.1:12001
[注册] device_01 注册成功
[心跳] 收到应答
[下发] "ON"
```

- **多设备联调**：在其他终端分别启动客户端，使用不同的 `-id`。同一 ID 已在线时，服务端会拒绝新连接，原连接保持在线。
- **断线重连**：连接失败或断开后，客户端等待 3 秒再连接并重新注册。异常断网后，若服务端尚未清理旧连接，同一 ID 的重连可能暂时被拒绝。
- **退出**：按 `Ctrl+C` 停止客户端和自动重连。
