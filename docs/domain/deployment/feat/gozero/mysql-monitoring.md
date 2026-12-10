# MySQL 监控

将 K3s 的 MySQL 8.4 接入现有 Prometheus 和 Grafana。验证可以查询数据库是否可达、当前连接数、查询速率、慢查询速率和 InnoDB 缓冲池指标。

已部署官方 `mysqld_exporter v0.21.0`，Prometheus 按 `job="mysql"` 抓取。监控账号仅有 `USAGE`，来源限制为 `ms-server` 的 Pod 网段 `10.42.0.0/24`，最多三个并发连接。凭据存于 `observability/mysql-exporter-config`。

Grafana 仪表板 UID 为 `mysql-k3s`，定义在 `deploy/k8s/observability/mysql-dashboard.json`。已从 Grafana 验证六个面板的全部查询，`mysql_up=1`。InnoDB 缓冲池页数使用 `mysql_global_status_buffer_pool_pages` 的 `state` 标签区分已用和空闲。
