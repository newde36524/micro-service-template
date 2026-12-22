# Proposal

## Why

按地址查找连接时，释放设备表读锁后地址可能被新连接复用。建连时分配唯一编号，使旧请求无法定位到复用地址的新连接。

## What Changes

- OnOpen 自动分配 connectionID，按编号管理发送、关闭及超时。
- 设备注册成功后发布设备 ID 到连接编号的映射，网络操作在设备表锁外执行。
- **BREAKING** NetServer.Send 和 Close 的首参从地址改为 uint64，同步更新仓库内调用方。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `tcp-device-delivery`: 建连与注册分离，注册应答失败不得留下在线绑定。

## Impact

common/netserver 和 apps/listener 及测试，外部协议不变。
