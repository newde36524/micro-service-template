## 对项目中的开发规范的约束

#### 一: 依赖的第三方服务

- 相关的依赖如`redis` 、`asynq`、`model`等字段定义和实例需要放到各自项目的`svc.ServiceContext` 中，严禁在其他地方到处都有实例化代码

#### 二: 代码风格

- `handle`层原则上不允许修改代码，仅仅依靠go-zero设置的模板来生成，除非`logic`层需要用到 `w http.ResponseWriter, r *http.Request`，那么允许再次修改`handle`层代码把需要的参数传到`logic`层使用
- 封装的公共工具代码存放到 根目录下 `common` 中，并在需要处引用
- 接口声明只需使用`GET`和`POST`，无需按照标准`RESTFULL`风格
- 异步任务使用`asynq`来实现，执行的代码注册在`job`项目中
- rpc代码定义在`sys`项目中
- 所有业务逻辑只在`logic`层实现

#### 三: API代码生成

- 对于`webapi`的项目如果要新增接口或字段，只允许修改`xxx.api`文件
- 对于`webapi`的项目 `go-zero`根据命令对 `xxx.api` 文件生成代码, 采用各个项目下执行 `make api`

#### 四: 数据库表创建、迁移记录和model生成
- 新增数据库表的sql文件保存在 `/atlas/tables`中，并且在`/atlas/schema.sql`中新增对应的导入语句,例如新增`demo_user.sql`时添加`-- atlas:import tables/demo_user.sql`
- 如果修改了字段名、索引名，那么就要在对应sql文件中的对应字段名上增加一行`-- atlas:renamed_from <oldname>`,例如:
```sql
  -- atlas:renamed_from name
  `nick_name` varchar(255) NOT NULL DEFAULT '' COMMENT '用户名称',
```
- `model`的代码生成依赖根目录的`make model`命令，禁止直接修改`xxx_gen.go`文件，这是命令生成的代码无需手动修改。
- 对于数据库迁移需要执行根目录 `make migrate-diff`命令，生成的迁移文件禁止直接修改，这用于检查本次开发对数据库做出了哪些变更。

#### 五: RPC
引用 [sys](./apps/sys/readme.md)