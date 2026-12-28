# 应用与端口

从仓库根目录进入相应的应用目录后执行 `go run .`，默认配置路径相对于该目录。用 `-f` 指定其他配置。每个应用的 README 包含运行前提和验证方法。

| 应用 | 默认配置 | 业务入口 | DevServer 配置端口 |
| --- | --- | --- | --- |
| [client](client/readme.md) | [client-api.yaml](client/etc/client-api.yaml) | HTTP 9002 | 6061 |
| [admin](admin/readme.md) | [admin-api.yaml](admin/etc/admin-api.yaml) | HTTP 9001，先补齐 Auth | 6062 |
| [listener](listener/README.md) | [listener.yaml](listener/etc/listener.yaml) | TCP 12001、gRPC 18081 | 6063 |
| [sys](sys/readme.md) | [sys.yaml](sys/etc/sys.yaml) | gRPC 18080 | 6064 |
| [job](job/README.md) | [job.yaml](job/etc/job.yaml) | Asynq 消费 | 6065 |
| [scheduler](scheduler/readme.md) | [scheduler-api.yaml](scheduler/etc/scheduler-api.yaml) | 定时投递 | 6066 |
| [iot](iot/README.md) | [iot.yaml](iot/etc/iot.yaml) | Kafka 消费 | 6067 |

DevServer 列表示 YAML 中的配置值。scheduler 入口没有显式调用 `SetUp()`，排查指标时应检查实际监听状态。[本地 Prometheus](../deploy/docker-compose/grafana/prometheus.yaml) 仅抓取前三项。

## 按场景选择服务

| 场景 | 调用路径 | 验证点 |
| --- | --- | --- |
| HTTP 调用内部服务 | client 或 admin → sys | DemoRPC.Ping 回显请求中的 ping |
| 设备上行 | 设备 → listener → Kafka → iot → sys | sys 标准输出含设备 ID 和原始 JSON |
| 设备下发 | client → listener → 已注册的设备 | HTTP 返回受理结果，设备端确认实际收到文本 |
| 定时任务 | scheduler → Redis → job | 每分钟执行一次示例任务 |

[架构图](../README.md#服务架构) · [基础依赖和监控](../docs/development/local-dev.md) · [RPC 开发](../docs/development/rpc.md)

新增应用时同步维护本表、根目录架构图和 [AGENTS.md 项目职责](../AGENTS.md#项目职责)。
