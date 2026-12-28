## Context
gnet 停机回调执行时收包可能仍在进行。
## Goals / Non-Goals
保留引擎唯一的推送函数字段，BaseContext 仅转发。HTTP 接口、路由、字段和数据库表、字段、索引均不变，无迁移。
## Decisions
读锁覆盖整个推送调用，写锁保护替换和卸载。无引擎时忽略安装并返回未配置错误。
## Risks / Trade-offs
慢推送会延迟停机，回调不得重入同一引擎的队列方法。
