# Tasks

## 1. 配置与验证

- [x] 1.1 修改 admin、sys、job、scheduler 的 DevServer.Port，检查差异仅涉及这四行配置。
- [x] 1.2 使用项目配置加载器读取六个应用的 YAML，核验端口唯一性及已有 Prometheus 目标一致性。
- [x] 1.3 执行 git diff --check 和 openspec validate separate-devserver-ports --strict，确认通过。
