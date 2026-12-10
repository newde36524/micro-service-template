# K3s MySQL 监控设计

当前 MySQL 在 `microservice` 命名空间，现有 Prometheus 与 Grafana 在 `observability`。新增独立的 `mysqld_exporter` Deployment 和 ClusterIP Service，经集群内 DNS 连接 MySQL，避免更新 MySQL StatefulSet 或重启数据库。

- 在 MySQL 新建专用监控账号，限制来源为集群 Pod 网段，限制并发连接数。先启用全局状态和变量采集，验证采集所需权限，避免授予业务表读取或写入权限。账密保存在 Kubernetes Secret。
- 在现有 Prometheus 增加 `job="mysql"`。在 Grafana 增加一个 MySQL 面板，显示可达状态、连接数、查询与慢查询速率及 InnoDB 缓冲池。
- 验收检查 Prometheus 抓取状态、`mysql_up{job="mysql"}=1`、连接数和查询计数，并通过 Grafana 数据源实际查询相关序列。

HTTP API、RPC 契约及数据库业务表、字段和索引无变更。数据库增加一个监控账号。
