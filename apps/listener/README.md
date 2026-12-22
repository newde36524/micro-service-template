# TCP 设备联调

仅在可信网络使用。设备自报 ID，HTTP 下发无需 JWT，任何能访问该接口的人都可向已知设备发送文本。

从仓库根目录分别在四个终端运行以下命令。client 沿用项目原有的本地依赖配置。

```sh
go run ./apps/listener -f apps/listener/etc/listener.yaml
go run ./apps/client -f apps/client/etc/client-api.yaml
go run ./apps/listener/cmd/tcpclient -id A1
go run ./apps/listener/cmd/tcpclient -addr 127.0.0.1:12001 -id B2
```

看到注册成功后，在另一个终端执行下发。

```sh
curl -H 'Content-Type: application/json' -d '{"deviceId":"A1","data":"ON"}' http://127.0.0.1:9002/v1/device/send
```

只有 A1 应打印 `[下发] "ON"`。响应的 `data.accepted=true` 表示服务端已提交异步写入，无法保证设备已收到或执行。关闭 A1 后再次调用会返回设备离线。

## 帧格式

类型占 1 字节，紧跟 2 字节无符号大端正文长度，再跟指定字节数的正文。

| 类型 | 正文 | 十六进制示例 |
| --- | --- | --- |
| 注册 | 1～64 位 ASCII 字母、数字、下划线或短横线，区分大小写 | 01 00 02 41 31 |
| 心跳 | 空 | 02 00 00 |
| 下发 | 1～4096 字节 UTF-8 文本 | 03 00 02 4F 4E |

首帧注册，服务端原帧应答注册及心跳。重复 ID 拒绝新连接。模拟客户端每 20 秒心跳，断开后等待 3 秒重新连接注册。服务端连续 60 秒未收到上行数据会关闭连接。收到半包也会重新计时，非法帧仍会触发断开。当前仅支持单实例，client 通过 ListenerRPC.Target 直连 listener 的 18081 端口。
