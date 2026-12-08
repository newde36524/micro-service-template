# Atlas 管理 MySQL 表结构

本目录使用 Atlas 的声明式工作流。[`schema.sql`](schema.sql) 是入口，通过 `-- atlas:import` 引入 [`tables/demo_user.sql`](tables/demo_user.sql)。每张表的文件保存完整的目标 DDL。Atlas 会读取目标数据库的现有结构，并生成将它同步到该定义所需的 SQL。[Atlas SQL Schema 文档](https://atlasgo.io/atlas-schema/sql)

## 准备环境

1. [安装 Atlas CLI](https://atlasgo.io/getting-started)，运行 `atlas version` 确认可用。
2. 在仓库根目录启动本地 MySQL，或使用已运行的 MySQL 8 数据库。Compose 将 MySQL 映射到宿主机的 `13306`，并在首次初始化数据目录时创建 `dev` 库。

   ```sh
   docker compose -f deploy/docker-compose/docker-compose.yml up -d mysql
   ```
3. 用实际账号和密码替换示例中的占位值。账号需能连接目标数据库并执行计划中的 DDL。密码含 URL 保留字符时，先做 URL 编码。

   ```sh
   export ATLAS_DATABASE_URL='mysql://用户名:密码@127.0.0.1:13306/dev'
   ```
4. 每张表必须包含指定的基础字段，例如：

  ```sql
  CREATE TABLE `<tablename>` (
    `id` bigint(20) NOT NULL AUTO_INCREMENT,
    `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `del_state` tinyint(4) NOT NULL DEFAULT '0' COMMENT '删除状态：0-未删除 1-已删除',
    `delete_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '删除时间',
    PRIMARY KEY (`id`)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='表备注';
  ```

以下命令均从仓库根目录执行。`--url` 指向要检查或修改的目标数据库，`--dev-url` 指向 Atlas 用于加载 SQL、计算差异的临时 MySQL 8 实例。使用 `docker://` 时需启动 Docker。[Atlas Dev Database 文档](https://atlasgo.io/concepts/dev-database)

## 预览并应用变更

1. 如果要改字段名或者索引名称，那么要在sql文件内的目标字段那行上方增加 `-- atlas:renamed_from <旧名字>`,下方给出例子
```sql
CREATE TABLE `demo_user` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `del_state` tinyint(4) NOT NULL DEFAULT '0' COMMENT '删除状态：0-未删除 1-已删除',
  `delete_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '删除时间',
  `user_id` bigint(20) NOT NULL DEFAULT '0' COMMENT '用户id',
  -- atlas:renamed_from name
  `nick_name` varchar(255) NOT NULL DEFAULT '' COMMENT '用户名称',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_userid` (`user_id`,`delete_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='demo用户表';
```
2. 改字段名、索引名、表名等严禁出现删除后再创建这个动作, 应该直接使用对应的改名语句不允许出现drop。
