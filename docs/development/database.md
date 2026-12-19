# 数据库、迁移与 Model

文中的项目路径均相对于仓库根目录。

- 表结构 SQL 放在 `atlas/tables/`。新增表时，在 `atlas/schema.sql` 添加对应的导入语句，例如 `-- atlas:import tables/demo_user.sql`。
- 每张表每个字段都必须设置备注（`COMMENT`），并包含以下基础字段。

  ```sql
  CREATE TABLE `demo_user` (
    `id` bigint(20) NOT NULL AUTO_INCREMENT,
    `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `del_state` bigint(20) NOT NULL DEFAULT '0' COMMENT '删除状态：0-未删除，非零-已删除',
    `delete_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '删除时间',
    PRIMARY KEY (`id`)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='demo用户表';
  ```

- 重命名字段或索引时，在对应定义的上一行添加 `-- atlas:renamed_from <oldname>`，例如：

  ```sql
  -- atlas:renamed_from name
  `nick_name` varchar(255) NOT NULL DEFAULT '' COMMENT '用户名称',
  ```

- 在仓库根目录直接执行 `make migrate-diff`，以已初始化的本地开发数据库为基线生成迁移，检查 SQL 和 `atlas.sum` 的变更，禁止修改生成的迁移文件和文件名称。

## Model 层数据库操作

- 在仓库根目录执行 `make model TABLE=<表名>` 生成 model，并按需更新 `internal/models.go` 中的字段和初始化。禁止手动修改 `*_gen.go`，不得修改 `.tpl` 模板。需要定制生成方法的行为时，在对应手写 model 上覆盖该方法。
- 自定义数据库读写方法放在对应数据表的 `<表名>model.go`。跨表事务可以共用事务入口，各表的 SQL 由对应 model 文件维护。
- 业务代码通过 `svcCtx.Models.XXXModel` 调用所有数据库操作，包括事务内的读写。

- 自定义查询优先从 model 的 `SelectBuilder()` 开始，使用 `github.com/Masterminds/squirrel` 构造条件。查询完整记录时可用 `sqlxutil.Get` 或 `sqlxutil.List`。
- 只查部分字段时，用 `.Columns(...)` 明确指定列。使用与查询列匹配的结果结构，或用 sqlx 的 `QueryRowPartialCtx`、`QueryRowsPartialCtx` 接收结果。不要用部分字段的查询结果做整行更新。
- 自定义更新优先使用 `squirrel.Update(m.table)` 构造更新语句，通过 model 的 `UpdateBuilderCtx` 执行。
- 事务内的读写必须使用传入的同一个 `sqlx.Session`。需要加行锁时，一般情况下只允许使用主键或唯一索引来查数据，在查询上追加 `.Suffix("FOR UPDATE")`，并在同一事务内完成状态判断和更新。

## 查询与事务

- 禁止在循环中调用数据库。涉及多个数据源时，批量查询后按关联键构建 map，在内存中匹配。
- 单条查询最多 JOIN 两张表，并由小表驱动大表。需要关联更多表时，优先评估通过冗余字段减少关联。
- 查询应至少命中一个二级索引，尽量避免全表扫描。对每条新增或修改的查询生成实际 SQL 并执行 `EXPLAIN`，检查索引命中情况。
- 多表数据库操作必须使用同一个事务，任一操作失败时统一回滚。
- 事务内只允许使用当前事务的 `sqlx.Session` 读写数据库，以及执行必要的内存计算和业务判断。禁止直接或间接调用第三方服务、发起 RPC、读写文件、访问 Redis、发送消息或投递异步任务。
- 必要的外部数据在开启事务前获取。依赖事务结果的外部副作用应在事务提交成功后通过[异步任务](async-tasks.md)执行。事务回滚或提交失败时不得投递或执行这些任务。
- 业务写入的幂等性由数据库唯一索引兜底。涉及唯一索引的记录使用 `del_state = <主键 ID>` 实现软删除，字段类型必须能容纳主键值。
- 保持 model 层简单，提供可供调用方组合的查询能力。
