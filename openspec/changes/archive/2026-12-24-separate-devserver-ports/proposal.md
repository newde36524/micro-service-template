# Proposal

## Why

六个应用中有五个 DevServer 使用 6061，同机启动会争用端口。admin 与现有 Prometheus 目标 6062 不一致。

## What Changes

- 保留 client 6061、listener 6063，调整 admin 6062、sys 6064、job 6065 和 scheduler 6066。

## Capabilities

### New Capabilities

- `devserver-ports` 约束本地默认开发端口唯一且与已有抓取目标一致。

### Modified Capabilities

- 无。

## Impact

仅调整四个应用默认 YAML 中的 DevServer.Port。无新增抓取目标。
