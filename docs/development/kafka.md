# Kafka 设备上行消息

[listener](../../apps/listener/README.md) 处理设备协议，[iot](../../apps/iot/README.md) 消费 Kafka 消息，[sys](../../apps/sys/readme.md) 通过 gRPC 接收键值并打印到标准输出。需要定时执行或延迟执行的任务使用 [Asynq](async-tasks.md)。

## 消息契约

| 项目 | 当前取值 |
| --- | --- |
| 主题 | `listener-topic`，本地启动脚本预建 1 个分区、1 个副本 |
| Key | 连接绑定的设备 ID，历史注册消息可能为空 |
| Value | [Packet](../../apps/listener/internal/protocol/frame.go) 序列化的 JSON，保留上行方向 |
| 消费组 | `iot`，无已提交位置时从最早可用消息开始 |
| RPC | [Sys.PrintIotMessage](../../apps/sys/proto/sys.proto)，`key` 为 string，`value` 为 bytes |

设备 `A1` 注册成功后，以 `A1` 作为 key 投递一条注册消息。消息的 `BodyLen` 按原始正文的字节数计算，`Data` 是 Go 对字节切片的 Base64 编码。

```json
{"BodyLen":2,"Code":1,"Flag":0,"Dst":0,"Data":"QTE="}
```

心跳（Code 为 2）只在 TCP 层处理，正常应答、续期并计入收包统计。已有的历史心跳仍会按原有消费进度转发。不要根据 Kafka 消息频率推断设备在线状态。

[PacketHandler](../../apps/listener/internal/handler/packet.go) 在校验、应答及注册绑定成功后调用 `PushQueue`。一个网络事件可能包含多帧。半包等待补齐，非法帧、下行应答和服务端下发的 `0x0003` 数据帧不投递。

## 投递和消费

1. [listener 配置](../../apps/listener/etc/listener.yaml) 的 `KqPusher.Addrs` 和 `Topic` 传给 [KafkaHandler](../../common/netserver/README.md#kafka-推送)。默认异步批量发送。入队立即报错会关闭连接，后续批量写入失败由依赖记录。设备收到应答不能证明 Kafka 已保存消息。
2. [iot 配置](../../apps/iot/etc/iot.yaml) 通过 `Brokers`、`Topic`、`Group` 订阅。`Conns`、`Consumers`、`Processors` 均为 1，`ForceCommit` 和 `CommitInOrder` 均为 false。[配置检查](../../apps/iot/internal/config/config.go) 拒绝破坏这一处理方式的组合。
3. [转发逻辑](../../apps/iot/internal/logic/forward.go) 不解析或重编码消息。RPC 失败时等待 1 秒后重试同一条，后续消息等待。正常返回后 kq 按周期提交消费进度。停机可取消重试，已经打印但未提交的消息可能再次打印。

需要独立处理同一批消息的新服务应使用独立消费组。若处理器写入业务数据，需另行设计幂等标识。同一设备重连注册时会复用设备 ID，不能单独用于去重。扩展分区前还应检查分区策略，当前默认发送策略不保证相同 key 进入同一分区。

## 排查消息链路

在仓库根目录执行以下只读检查。

```sh
docker compose -f deploy/docker-compose/docker-compose.yml ps kafka zookeeper
docker logs --tail 50 kafka
docker exec kafka kafka-topics.sh --bootstrap-server 127.0.0.1:9092 --describe --topic listener-topic
docker exec kafka kafka-consumer-groups.sh --bootstrap-server 127.0.0.1:9092 --describe --group iot
```

| 现象 | 检查方法 |
| --- | --- |
| `127.0.0.1:9092` 拒绝连接 | 按[本地开发环境](local-dev.md#按需启动)启动依赖。6067 开始监听仅说明开发服务启动 |
| 主题不存在 | 等待初始化脚本。本地关闭了按需建主题。核对实际容器加载的 `KAFKA_CREATE_TOPICS` 与两端主题名 |
| 宿主机无法解析 `kafka` | 检查实际 broker 通告地址。本地 Compose 通告 `127.0.0.1:9092`，仅适合宿主机或 broker 自身访问 |
| 组不存在或 `CURRENT-OFFSET` 为空 | 确认 iot 是否启动并成功处理过消息。首次成功提交之前可能没有消费位置 |
| `LOG-END-OFFSET` 增长但 `LAG` 不降 | 查看 iot 的 RPC 重试日志，检查 sys 的 18080 端口及新方法是否已部署 |
| 已消费但找不到打印结果 | 在 sys 的标准输出搜索 `iot uplink`，确认消费组和设备 ID |

本地镜像默认使用包含容器主机名的数据目录。更换容器前核对数据卷及 `log.dirs`，需要保留历史消息时先备份。
