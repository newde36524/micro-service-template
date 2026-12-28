## Why

模板没有正式自检映射，RPC 修改后难以判断是否验证了依赖方。M5 实验还发现含“临时”的开发任务漏掉了已审核提醒，需要可复现的验收样本。

## What Changes

- 为模板三个 RPC 契约和对应生成文件建立显式映射，安装到本机当前项目。
- 用独立 Harness 的可重复回归验证召回、验证凭据和只读优化建议。保留人工审核。

## Capabilities

### New Capabilities

- `harness-verification` 规定模板对本机自检、回归和评估结果的要求。

### Modified Capabilities

无。

## Impact

仅涉及模板自检配置与使用说明。配套 CLI 位于独立 micro-service-harness 仓库。无需改动业务服务、数据库或 Makefile。
