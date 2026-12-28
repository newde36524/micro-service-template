# 共享数据访问层

[DBConf](conf/dbconf.go) 从 `DB.DataSource` 创建 MySQL 连接。[NewModels](models.go) 使用数据库和缓存配置初始化 `Models`，通过 `generate()` 组装各表的 model。应用将模型集合嵌入各自的 ServiceContext。

## 接入一张表

1. 在 [Atlas](../atlas/README.md) 中维护表结构，确保生成所用的数据库已经包含目标表。
2. 在仓库根目录运行 `make model TABLE=demo_user`。其他数据库可通过 `URL` 指定 MySQL DSN，详见[脚本说明](../script/readme.md)。
3. 将定制逻辑写在[手写 model](model/demousermodel.go)，保留[生成文件](model/demousermodel_gen.go)交给工具维护。
4. 在 [models.go](models.go) 增加字段并在 `generate()` 初始化，参考 `DemoUserModel`。业务代码通过 `svcCtx.Models` 使用。

查询、事务和软删除约定见[数据库开发规范](../docs/development/database.md)。
