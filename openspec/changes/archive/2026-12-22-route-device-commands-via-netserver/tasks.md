# Tasks

## 1. 地址绑定和命令下发

- [x] 1.1 调整连接池的打开与释放顺序，测试同地址冲突、关闭后复用和旧事件清理。
- [x] 1.2 PacketHandler 维护 ID 与地址，共享到 ServiceContext，测试重复注册、应答失败、心跳和解绑。
- [x] 1.3 移除 session.Registry，下发改调 NetServer.Send，用替身断言地址、帧、离线与写入失败，验证并发重连无串发。

## 2. 验证

- [x] 2.1 gofmt 后运行 go test -race ./common/netserver/... ./apps/listener/... ./apps/client/... 和 make lint，复查差异并复测，接口定义不变无需重新生成。
- [x] 2.2 双客户端联调确认定向下发与离线错误，严格校验变更。
