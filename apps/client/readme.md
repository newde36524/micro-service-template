当前项目展示api声明的基本代码

### Redis 缓存查询示例

1. 在 MySQL 的目标数据库中执行 `sql/cache_demo.sql`，创建示例表并写入 ID 为 1 的记录。
2. 在 `etc/client-api.yaml` 中填写 `MySQLDSN`，使用现有 `Redis` 配置启动客户端。
3. 调用 `curl -i http://127.0.0.1:9002/v1/cache/items/1`。记录存在时返回 `id` 和 `name`，不存在时返回 HTTP 404。

布隆过滤器记录尝试写入缓存的 ID。过滤器判定可能存在时读取 Redis，Redis 未命中或不可用时回查 MySQL。过滤器判定不存在时直接回查 MySQL，因此冷启动和 Redis 数据丢失后仍可读取新旧记录。命中记录缓存 5 分钟，数据库确认不存在的 ID 缓存 30 秒。未配置 MySQL 时，回源请求返回 HTTP 503。
