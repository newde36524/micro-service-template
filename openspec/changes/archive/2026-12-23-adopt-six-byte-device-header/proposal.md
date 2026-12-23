# Proposal

## Why

现有设备帧采用单字节类型和两字节正文长度，无法直接表达参考协议的双字节功能码、细分标志和方向。明确区分设备上行与服务端下行，还能让两端在读完帧头时就拒绝方向错误的报文。

## What Changes

- **BREAKING** TCP 服务端与模拟硬件同步切换至六字节固定帧头，按正文长度拆包。
- 明确注册、心跳、应答和下发的功能码、方向及保留标志。保持现有业务限制和监控口径。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `tcp-device-delivery` 更新帧解析、注册保活、定向发送及模拟硬件的线协议。

## Impact

改动 apps/listener 内的协议、处理器、下发编码、cmd/tcpclient、测试和联调文档。旧设备需同步升级。
