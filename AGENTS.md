## 对项目中的开发规范的约束
#### 一: 依赖的第三方服务

- 相关的依赖如`redis` 、`asynq`、`model`等实例需要放到 `ServiceContext` 中

#### 二: 代码风格

- `handle`层原则上不允许修改代码，仅仅依靠go-zero设置的模板来生成，除非`logic`层需要用到 `w http.ResponseWriter, r *http.Request`，那么允许再次修改`handle`层代码把需要的参数传到`logic`层使用
- 封装的公共工具代码存放到 根目录下 `common` 中，并在需要处引用
- 接口声明只需使用`GET`和`POST`，无需按照标准`RESTFULL`风格
- 异步任务使用`asynq`来实现，执行的代码注册在`job`项目中
- rpc代码定义在`sys`项目中
- 所有业务逻辑只在`logic`层实现

#### 三: 代码生成
- go-zero 根据命令对 xxx.api 文件生成代码, 采用各个项目下执行 `make api`

#### 四: 其他
