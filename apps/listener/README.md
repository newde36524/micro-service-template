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

帧由固定 6 字节帧头和正文组成，总字节数为 `6 + BodyLen`，无分隔符。旧版 3 字节帧头与此格式不兼容，设备与服务端需同步升级。

| 字节偏移 | 字段 | 约定 |
| --- | --- | --- |
| 0～1 | BodyLen | 大端 uint16，仅计算正文字节数 |
| 2～3 | Code | 大端 uint16，注册 0x0001、心跳 0x0002、命令 0x0003 |
| 4 | Flag | 保留，必须为 0 |
| 5 | Dst | 0 表示设备上行，1 表示服务端下行 |
| 6 起 | Data | BodyLen 字节，心跳为空 |

| 报文 | 正文 | 十六进制示例 |
| --- | --- | --- |
| 注册 | 1～64 字节 ASCII 字母、数字、下划线或短横线，区分大小写 | 00 02 00 01 00 00 41 31 |
| 注册应答 | 原设备 ID | 00 02 00 01 00 01 41 31 |
| 心跳 | 空 | 00 00 00 02 00 00 |
| 心跳应答 | 空 | 00 00 00 02 00 01 |
| 命令下发 | 1～4096 字节 UTF-8 文本 | 00 02 00 03 00 01 4F 4E |

首帧必须注册，服务端应答保留功能码和正文，将方向改为下行。重复 ID 拒绝新连接。模拟客户端每 20 秒心跳，断开后等待 3 秒重新连接注册。服务端连续 60 秒未收到上行数据会关闭连接。收到半包也会重新计时，非法帧仍会触发断开。当前仅支持单实例，client 通过 ListenerRPC.Target 直连 listener 的 18081 端口。

## Prometheus 与 Grafana

在仓库根目录执行 `make docker_grafana` 并运行新版 listener。若 Prometheus 已在运行，更新抓取配置后执行以下命令热加载。

```sh
docker compose -f deploy/docker-compose/docker-compose.grafana.yml kill -s HUP prometheus
curl -fsS http://127.0.0.1:6063/metrics | grep listener_tcp_
```

在 [Prometheus 目标页](http://127.0.0.1:9090/targets) 确认 listener 为 UP，再打开 [Grafana TCP 设备连接与收包](http://127.0.0.1:3000/d/listener-tcp)。本地每 15 秒抓取一次，QPS 至少需要两个样本。6063 端口供 Docker 访问，只在可信网络开放。

| 指标 | 口径 |
| --- | --- |
| `listener_tcp_connections` | 已建立且未关闭的 TCP 连接，包含待注册连接 |
| `listener_tcp_packets_received_total` | 当前进程累计拆出的完整上行帧，注册或心跳各计一次，重启归零 |
| `sum(rate(listener_tcp_packets_received_total{job="listener"}[1m]))` | 最近一分钟平均每秒收包数 |
| `up{job="listener"}` | 1 表示抓取成功，0 表示抓取失败 |

按上面的命令启动两个设备。建立连接后在线数增加 2，两个注册帧让收包数增加 2，每轮心跳再增加 2。退出一个模拟客户端后在线数减少 1。半包等补齐才计数，粘包逐帧计数。已拆出的注册帧即使因 ID 冲突被拒绝也计数。非法包头、应答和下行命令不计入收包。

### 自然周期收包统计

在仪表盘顶部的「收包统计周期」选择 1、5、10、15、30 分钟、每小时（默认）、每天或每月。也可输入自定义分钟数（1 至 1440 的正整数）并回车。所有周期按上海时间划分。

- 「本期收包」从周期起点累计至仪表盘的结束时刻。例如 14:37 查看每小时从 14:00 算起，选择 5 分钟从 14:35 算起。
- 「分时收包」以各周期起点标记柱子，回看约 12 个周期，最多 90 天。最早一段及当前段可能不完整。分钟从每天零点开始分段，不能整除一天时最后一段缩短。自然月从每月 1 日零点开始。
- 「进程累计收包」在 listener 重启时归零。自然周期统计按每个实例相邻 15 秒采样点的差值累加，遇到计数回退按重置后的值计算。恰好结束于周期边界的采样区间归入上一期。无有效样本时显示暂无样本。抓取中断、周期边界与进程重启附近可能存在误差，不用于精确计费。

Prometheus 对全部任务保留 90 天数据，已过期数据无法补回。修改抓取间隔时需同步更新分时查询中的采样步长和偏移。仪表盘中的 44640 是月选项的最大回看分钟数（31 天），归属月份按实际日期计算。

已有环境更新保留期需要重建 Prometheus 容器，保留原数据卷。在仓库根目录运行以下命令，待服务就绪后检查保留期。

```sh
docker compose -f deploy/docker-compose/docker-compose.grafana.yml up -d --no-deps prometheus
curl -fsS http://127.0.0.1:9090/api/v1/status/flags | jq -r '.data["storage.tsdb.retention.time"]'
```
