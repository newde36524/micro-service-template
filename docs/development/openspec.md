# 需求迭代与设计

按 OpenSpec 的 `spec-driven` 工作流处理需求迭代。先按[任务索引](../../AGENTS.md#按需阅读)确定影响范围。

用户要求深度评审，或支付、状态机、跨服务一致性等复杂需求仍有关键决策待定时，可在提案前使用 [grill-me](../../.agents/skills/grill-me/SKILL.md)。已有探索结论直接复用，简单需求跳过此步骤。

1. **提案**。用 `openspec list --json` 查找进行中的变更，阅读相关主规范和实现。需求待澄清时用 `openspec-explore`。已有变更用 `openspec-update-change`，新需求用 `openspec-propose`。在 `openspec/changes/<change-id>/` 编写提案、需求增量、设计和任务清单。运行 `openspec validate <change-id> --strict`，通过后提交方案供用户确认。
2. **实施**。获得用户对方案的确认后，使用 `openspec-apply-change` 修改代码。完成一项再勾选 `tasks.md` 对应条目。需求或设计发生实质变化时，先更新方案，经用户确认后再实施变化部分。
3. **验证与归档**。逐项核对验收场景，按变更类型执行验证（Go 变更见 [Go 验证](go.md#验证)），再次严格校验该变更。任务完成且验证通过后，使用 `openspec-archive-change` 将增量合入 `openspec/specs/<capability>/spec.md`，检查主规范和 `openspec/changes/archive/` 下的归档结果。

`design.md` 应说明相对现有实现的变化，明确 HTTP 接口、路由、字段和数据库表、字段、索引是否变化。涉及迁移或兼容性时，说明处理方式。
