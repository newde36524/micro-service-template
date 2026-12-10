# 指标 Vec 演示接口

将治理模块中写死配置的指标演示拆成 Gauge、Counter、Histogram 和 Summary 四个 HTTP 接口。请求字段覆盖当前 go-zero 版本中对应构造函数的全部配置。重复提交同一配置应成功，同名冲突应返回业务错误。

已生成四条路由及其 handler，验证了 JSON 解析、配置映射、请求参数校验、并发重复注册与同名冲突。client 测试和仓库 lint 均已通过。

每次成功调用 Vec 接口都记录一个实际数值，重复提交使用已注册的 Vec。K3s 内的 Prometheus 通过 `client.microservice.svc.cluster.local:9101/metrics` 采集。

已发布 client 镜像 `vec-write-20261210083645`。验收使用标签 `label1="verify_0088a113ba"`，每个接口提交两次。Grafana 的 Prometheus 数据源查询到 Gauge 为 42，Counter 为 6，Histogram 的 count 为 2、sum 为 0.5，Summary 的 count 为 2、sum 为 1.5。
