# Tasks

## 1. 独立处理器

- [x] 1.1 实现 ErrorHandler，内存测试覆盖正常关闭、带错关闭、重复终止、终止后 panic、原值传播和恢复行为。
- [x] 1.2 实现 DurationHandler，使用可控时间测试零值、分片、多帧、提前退出、panic、并发峰值和直方图样本。
- [x] 1.3 实现 TraceHandler，使用内存追踪器测试父子关系、上下文值保留、事件隔离、异常结束、未采样及默认 provider 行为。
- [x] 1.4 逐个及换序组合测试，验证 Next 执行一次、无相互依赖，运行基准对比耗时与分配。

## 2. 接入与验证

- [x] 2.1 仅在 listener 注册区追加处理器，重复初始化验证无重复注册，使用模拟连接回归在线、完整帧、注册拒绝、应答失败和关闭行为。
- [x] 2.2 核对默认采集器输出及查询示例，验证进程指标可用性、缺失样本处理和无高基数标签。
- [x] 2.3 执行 gofmt、go test -race ./common/netserver/... ./apps/listener/... 和根目录 make lint，检查自动修复并复测。无接口生成步骤。
- [x] 2.4 检查差异确认 pipeline、上下文和业务代码未改，逐项验收并执行 openspec validate add-netserver-observability-handlers --strict。
