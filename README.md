# micro-service-template

基于go-zero、rpc、asynq、redis搭建的微服务事件驱动架构模板


### 本地链路追踪与指标

在仓库根目录启动 Tempo、Prometheus 和 Grafana：

```sh
docker compose -f deploy/docker-compose/docker-compose.yml \
  -f deploy/docker-compose/docker-compose.grafana.yml up -d tempo prometheus loki alloy grafana
```

启动 admin 前，请在其配置中填写启动所需的 `Auth.AccessSecret` 和 `Auth.AccessExpire`。在宿主机启动 client 和 admin 后访问各自的 API。两个服务通过 go-zero 的 OTLP gRPC exporter 将追踪发送到 `127.0.0.1:4317`，本地采样率为 100%。例如，可请求客户端的 `http://127.0.0.1:9002/v1/helloworld` 生成一条追踪。

打开 [Grafana](http://127.0.0.1:3000)，首次登录使用默认账号 `admin` 和密码 `123456`。进入 **Explore**，选择 **Tempo**，使用 TraceQL 查询：

```traceql
{ resource.service.name = "client-api" || resource.service.name = "admin-api" }
```

Tempo 在本地卷保留 48 小时的追踪数据。如果 API 也运行在同一个 Compose 网络内，将其 `Telemetry.Endpoint` 改为 `tempo:4317`。

client 和 admin 通过 go-zero 的 `DevServer` 分别在宿主机的 `6061` 和 `6062` 暴露 `/metrics`。Prometheus 每 15 秒通过 `host.docker.internal` 抓取一次，数据存入本地卷。重启两个 API 使端口配置生效，然后到 [Prometheus Targets](http://127.0.0.1:9090/targets) 检查两个目标是否为 **UP**。也可以在 Grafana **Explore** 中选择 **Prometheus**，查询 `up{job=~"client-api|admin-api"}`。

如果 Grafana 已经在运行，使用相同的两个 `-f` 参数执行 `docker compose ... restart grafana`，让它重新加载数据源配置。

### 本地日志

从 `apps/<服务名>` 目录运行服务，并使用文件日志配置 `Log.Mode: file` 和 `Log.Path: logs`。Alloy 自动发现 `apps/<服务名>/logs/*.log` 并发送到 Loki。新增服务遵循此目录约定即可自动采集。

在 Grafana 的 **Explore → Loki** 中用 `{service="<服务目录名>"}` 查询日志，例如 `{service="job"}`。访问 client 的 `/v1/helloworld` 后，可用以下查询查看对应日志：

```logql
{service="client"} |= "[HelloWorldLogic] log info helloworld"
```

### MySQL 表结构管理

表结构定义位于 `atlas/`。安装、预览和应用变更的步骤见 [Atlas 使用说明](atlas/README.md)。
