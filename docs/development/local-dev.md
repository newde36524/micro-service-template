# 本地开发环境

以下命令均从仓库根目录执行。应用在宿主机运行，基础依赖由 [Docker Compose](../../deploy/docker-compose/docker-compose.yml) 启动。查看[应用端口和默认配置](../../apps/readme.md)。

## 按需启动

| 组件 | 宿主机端口 | 用途 |
| --- | --- | --- |
| Redis | 6379 | 缓存、Asynq 队列 |
| MySQL | 13306 | 容器内 3306，首次初始化创建 dev 库 |
| Kafka、ZooKeeper | 9092、2181 | 设备上行主题和 broker 协调 |
| Asynqmon | 8980 | [查看队列和重试](http://127.0.0.1:8980) |
| etcd | 2379 | 可选服务发现，本地 RPC 默认直连 |

设备链路需要 Redis 和 Kafka。Compose 会同时启动 Kafka 依赖的 ZooKeeper。只做消息转发和打印验证时无需初始化业务表。

```sh
docker compose -f deploy/docker-compose/docker-compose.yml up -d redis kafka
docker compose -f deploy/docker-compose/docker-compose.yml ps
docker exec kafka kafka-topics.sh --bootstrap-server 127.0.0.1:9092 --describe --topic listener-topic
```

首次启动时 Kafka 端口可能先于主题就绪。看到分区 0 有有效的 Leader 后再启动应用。若报连接拒绝、主题不存在或消费积压，见 [Kafka 排查](kafka.md#排查消息链路)。

## 启动全部基础依赖

先准备宿主机普通文件 `$HOME/.config/micro-service-template/mysql-root-password`，内容为本地 MySQL 初始化密码。目录需提前创建，保留已有文件，避免提交凭据。核对各应用 `DB.DataSource`、`Cache` 与实际数据库及 Redis 配置。已有 MySQL 数据目录不会因更改初始化文件而重置密码。

```sh
test -f "$HOME/.config/micro-service-template/mysql-root-password" && make docker_base_dev
```

若未启动，首先确认文件存在且可读。MySQL 数据挂载在 `deploy/docker-compose/data/mysql/data`。建表与升级参考 [Atlas](../../atlas/README.md)。Compose 不会启动七个 Go 应用。

## 指标、链路与日志

```sh
make docker_grafana
```

[可观测性 Compose](../../deploy/docker-compose/docker-compose.grafana.yml) 启动 Grafana、Prometheus、Tempo、Loki 和 Alloy。打开 [Grafana](http://127.0.0.1:3000) 或 [Prometheus 抓取状态](http://127.0.0.1:9090/targets)。Tempo 在宿主机接收 OTLP gRPC 4317。

[抓取配置](../../deploy/docker-compose/grafana/prometheus.yaml) 每 15 秒访问 `host.docker.internal` 上的 6061、6062、6063。iot 的 6067 仅绑定本机回环地址，未加入抓取列表。查看 [Listener 看板](../../apps/listener/README.md#grafana-监控看板) 或直接检查已启动服务的指标。

```sh
curl -fsS http://127.0.0.1:6063/metrics
curl -fsS http://127.0.0.1:6067/metrics
```

文件日志路径相对于应用启动目录。例如从 `apps/job` 启动时，示例任务日志位于 `apps/job/logs/access.log`。设备上行消息由 [sys](../../apps/sys/readme.md) 直接打印到标准输出，在运行 sys 的终端查看。
