# Git 提交

- 遵循 [Conventional Commits](https://www.conventionalcommits.org/zh-hans/v1.0.0/)，提交标题使用 `<type>(<scope>): <description>`，例如 `fix(client): 修复登录令牌过期判断错误`。
- 作用域 `scope` 优先使用受影响的项目名或模块名。省略作用域时一并省略括号，例如 `docs: 更新开发规范`。
- 描述 `description` 使用中文，简洁说明本次变更，不加句末标点。
- 不同目的的变更尽量拆分提交，按每次提交的主要目的选择类型。
- 破坏性变更在冒号前加 `!`，例如 `feat(client)!: 调整登录接口响应结构` 或 `feat!: 移除旧版接口`，并在提交正文或 `BREAKING CHANGE:` 页脚中说明兼容性影响和迁移方式。

## 提交类型

| 类型 | 用途 |
| --- | --- |
| `feat` | 新增功能或实现业务需求 |
| `fix` | 修复缺陷 |
| `docs` | 修改文档 |
| `style` | 调整代码格式，不改变逻辑 |
| `refactor` | 重构代码，不改变外部行为 |
| `perf` | 优化性能 |
| `test` | 新增或修改测试 |
| `build` | 修改构建系统或依赖 |
| `ci` | 修改持续集成流程 |
| `chore` | 维护辅助工具或处理其他杂项配置 |
| `revert` | 回滚历史提交 |
