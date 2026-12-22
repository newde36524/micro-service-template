# Tasks

## 1. 连接地址与注册

- [ ] 1.1 在 OnOpen 初始化连接状态并继续管道，测试未注册连接隔离、地址保存及后续处理器调用。
- [ ] 1.2 注册和关闭复用连接状态，测试应答失败、重复 ID、同 IP 多端口及断线清理。

## 2. 验证

- [ ] 2.1 gofmt 后运行 go test -race ./common/netserver/... ./apps/listener/... ./apps/client/... 和 make lint，检查差异并复测。接口未变，无需生成代码。
- [ ] 2.2 验证同 IP 双客户端定向下发及断开隔离，运行 OpenSpec 严格校验。
