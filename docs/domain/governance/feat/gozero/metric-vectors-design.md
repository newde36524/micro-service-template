# 指标 Vec 接口设计

现有 `GET /v1/governance/metrics` 无请求参数，在 logic 中写死 `GaugeVecOpts`。拟拆为四个接收 JSON 的 POST 接口，分别调用对应构造函数。原路由由以下四条路由替代。

| 新接口 | 构造函数 | 新增请求字段 |
| --- | --- | --- |
| `POST /v1/governance/metrics/gauge` | `metric.NewGaugeVec` | `namespace`、`subsystem`、`name`、`help`、`labels` |
| `POST /v1/governance/metrics/counter` | `metric.NewCounterVec` | `namespace`、`subsystem`、`name`、`help`、`labels` |
| `POST /v1/governance/metrics/histogram` | `metric.NewHistogramVec` | 公共字段及 `buckets`、`constLabels` |
| `POST /v1/governance/metrics/summary` | `metric.NewSummaryVec` | 公共字段及 `objectives`，公共字段在 Go 中组装为 `VecOpt` |

| 字段 | 类型与说明 |
| --- | --- |
| `namespace` | 可选字符串，指标命名空间 |
| `subsystem` | 可选字符串，子系统名 |
| `name` | 必填字符串，指标名 |
| `help` | 必填字符串，指标说明 |
| `labels` | 可选字符串数组，可变标签名，保留输入顺序 |
| `buckets` | 可选数字数组，有限且严格递增的直方图桶边界，省略时沿用默认值 |
| `constLabels` | 可选字符串键值对象，直方图固定标签 |
| `objectives` | 可选键值对象，如 `{"0.95":0.01}`。键表示分位数，值表示允许误差，转换为 `map[float64]float64` |

沿用通用响应格式，无新增响应字段。数据库表、字段、索引及 RPC 契约无变更。

在 logic 校验配置。构造函数会向进程级 registry 注册，且出现冲突时可能 panic。按完整指标名串行处理注册，同配置重试复用已注册指标，配置冲突返回业务错误，并将构造阶段的注册冲突转为受控错误。注册仅影响当前进程的指标定义。

更新 `governance.api` 后运行 `make -C apps/client api`。测试覆盖四条路由、各字段映射、非法配置、重复与并发请求，以及同名冲突，再运行 client 测试和 `make lint`。

## 后续变更：写入样本并接入采集

现有接口只注册 Vec。四条 POST 路由均新增必填数字 `value` 和可选的字符串数组 `labelValues`。标签值顺序与 `labels` 一致，有可变标签时必须提供等量标签值。显式传入零是合法请求，省略 `value` 返回参数错误。

| HTTP 路由 | `value` 的含义 |
| --- | --- |
| `POST /v1/governance/metrics/gauge` | 使用 `Set` 保存当前值 |
| `POST /v1/governance/metrics/counter` | 使用 `Add` 累加非负增量 |
| `POST /v1/governance/metrics/histogram` | 使用 `ObserveFloat` 记录一个观测值 |
| `POST /v1/governance/metrics/summary` | 使用 `Observe` 记录一个观测值 |

沿用指标配置冲突规则。首次有效请求先注册并记录样本，后续有效请求复用相同 Vec 并记录新样本。Counter 和观测接口每次成功请求都计入，重复发送会重复计数。

在 client 启用 go-zero Prometheus 指标监听，只在集群内开放采集端口。采集关闭时返回错误，以免请求成功但样本未记录。将 client 加入现有 Prometheus 采集配置，更新 `test/metric.http` 的示例，并验证 Grafana 中能查到四类实际样本。业务响应结构、RPC 契约、数据库表、字段和索引无变更。
