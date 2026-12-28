# Atlas 与 MySQL 表结构

[schema.sql](schema.sql) 通过 `-- atlas:import` 引入[表定义](tables/demo_user.sql)。根目录 [atlas.hcl](../atlas.hcl) 配置临时数据库、迁移目录和比较规则。以下命令在仓库根目录执行。

## 准备和预览

安装 [Atlas CLI](https://atlasgo.io/getting-started)，按[本地开发环境](../docs/development/local-dev.md#启动全部基础依赖)准备 MySQL 密码文件，再启动数据库。首次初始化会创建 `dev` 库，表结构仍需单独管理。

```sh
atlas version
docker compose -f deploy/docker-compose/docker-compose.yml up -d mysql
```

将环境变量 `ATLAS_DATABASE_URL` 设置为实际的 Atlas 连接 URL，格式为 `mysql://用户名:密码@127.0.0.1:13306/dev`，凭据中的保留字符需 URL 编码。默认临时库使用 Docker 中的 MySQL 8，可通过 `ATLAS_DEV_URL` 指定独立的临时数据库。

```sh
atlas schema diff --env schema-check --from "${ATLAS_DATABASE_URL:?请先配置数据库地址}" --to file://atlas/schema.sql
```

此命令只输出差异。`schema-check` 跳过删除库、修改库和删除整表，仍需检查列和索引的变化。

## 生成迁移

1. 修改 `tables/` 下的目标 DDL。新增文件时，在 `schema.sql` 中追加导入。重命名字段或索引时，在新定义上一行写 `-- atlas:renamed_from 旧名称`，参考 [nick_name](tables/demo_user.sql)。
2. 在已配置 `ATLAS_DATABASE_URL` 的终端运行 `make migrate-diff TARGET_URL="${ATLAS_DATABASE_URL:?请先配置数据库地址}"`。省略 `TARGET_URL` 时使用 [Makefile](../Makefile) 中的本地默认值。显式传空值会走不同的版本化迁移分支。
3. 审核 [migrations](migrations/) 下的 SQL 和 `atlas.sum`，确认重命名没有产生删除再创建的操作。不要手改生成的迁移文件或文件名。生成操作本身不会把 SQL 应用到目标数据库。

新表字段、索引及 Model 约定以[数据库开发规范](../docs/development/database.md)为准。现有 `demo_user.del_state` 是 tinyint，不能直接套用大整数主键作为删除标记。
