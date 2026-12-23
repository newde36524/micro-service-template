# Tasks

## 1. 定长读取

- [x] 1.1 实现并注释 TryRead，测试非正长度、无连接、半包补齐、恰好读完、剩余字节和底层错误。
- [x] 1.2 迁移 PacketHandler 的整帧读取，验证分段帧头和正文、粘包、异常关闭、收包计数及下发回归。

## 2. 验证

- [x] 2.1 执行 gofmt、go test -race ./common/netserver/... ./apps/listener/... ./apps/client/... 和 make lint，检查自动修复并复测。无需生成 HTTP 或 RPC 代码。
- [x] 2.2 严格校验变更并核对规范。
