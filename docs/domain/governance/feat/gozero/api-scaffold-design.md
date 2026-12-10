# 治理 API 骨架设计

状态：骨架已生成并验证。

## 相对现有实现的变更

当前 client API 没有治理路由。新增 `apps/client/api/governance.api`，导入 `client.api`，通过独立的 `@server` 分组设置前缀 `/v1/governance`。首版使用 GET，沿用 client 演示接口的认证方式。暂不定义专用请求参数和响应字段。

## HTTP API 变更清单

```text
GET /v1/governance/breaker
新增接口  熔断演示

GET /v1/governance/limit
新增接口  限流演示

GET /v1/governance/fallback
新增接口  降级演示

GET /v1/governance/metrics
新增接口  数据指标监控演示
```

## 实现与验证

- 执行 `make -C apps/client api` 生成路由、handler 和 logic 占位文件，检查生成结果。
- 验证四条路由已注册，运行 client Go 测试及 `make lint`。
- 数据库、RPC、治理中间件及 Prometheus 配置均无需调整。

已通过 API 生成比对、四条路由注册测试、client Go 测试及 `make lint`。
