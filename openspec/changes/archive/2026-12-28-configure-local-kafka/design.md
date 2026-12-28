## Context
listener 在宿主机运行，Kafka 在 Docker 内运行。
## Goals / Non-Goals
支持本机客户端，不提供远程接入。HTTP 接口、路由、字段及数据库表、字段、索引均不变。
## Decisions
使用 IPv4 回环地址通告现有映射端口。沿用镜像初始化脚本指定单分区单副本主题，保持按需自动建主题关闭。
## Risks / Trade-offs
已有容器需应用新配置，历史主题不迁移。隔离验证时仅覆盖容器名称，避免触碰已有实例。
