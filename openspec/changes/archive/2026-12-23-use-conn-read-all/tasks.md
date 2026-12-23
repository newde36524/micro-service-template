# Tasks

## 1. 连续读取

- [x] 1.1 完善 TryRead 与 ReadAll 的数据所有权、错误传播及推进检查，测试重复预读、半包、连续帧、无进展和错误。
- [x] 1.2 接入 listener 业务回调，验证注册顺序、应答正文、拒绝后停止、六字节报文和 RPC 下发。
- [x] 1.3 对齐现有监控装配和测试，验证整帧计数、失败不误计和重复实例化。

## 2. 验证

- [x] 2.1 执行 gofmt、go test -race ./common/netserver/... ./apps/listener/... ./apps/client/...、make lint，检查自动修复并复测。无需生成 HTTP 或 RPC 代码。
- [x] 2.2 验证真实 TCP 分段注册、连续心跳、监控与定向下发，严格校验变更。
