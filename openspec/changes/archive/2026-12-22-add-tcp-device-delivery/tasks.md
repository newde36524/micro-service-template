# Tasks

## 1. TCP 会话

- [x] 1.1 修复默认处理器注册和续期，测试管道顺序、空闲超时、旧定时回调和断线清理。
- [x] 1.2 实现编解码并记录协议示例，测试分片、粘包、非法类型、长度边界、ID 字符和多字节文本。
- [x] 1.3 注册 PacketHandler 并共享会话表，测试注册应答、未注册心跳、保活、重复注册、并发冲突、重连与旧连接清理。
- [x] 1.4 实现 cmd/tcpclient，测试注册、心跳、接收和重连，提供启动示例。

## 2. RPC 与 client

- [x] 2.1 修改 listener.proto，运行 make -C apps/listener api，切换入口并验证 Ping 和 SendData 均可调用且描述符无冲突。
- [x] 2.2 实现定向发送，测试非法参数、离线、并发断开、提交失败和仅目标连接收到正确帧。
- [x] 2.3 新增无 JWT 的 .api 分组、ListenerRPC 配置和调用逻辑，运行 make -C apps/client api，检查生成路由和配置加载，在 logic 测试参数、上下文传递与错误映射。

## 3. 联调与验证

- [x] 3.1 启动两端及两个 TCP 客户端，无令牌调用示例，验证目标收到 ON、另一端无数据、持续心跳超过一分钟仍在线、断开后返回离线。
- [x] 3.2 gofmt 手写代码，运行 go test -race ./common/netserver/... ./apps/listener/... ./apps/client/... 和根目录 make lint，检查自动修复并复测受影响包。
