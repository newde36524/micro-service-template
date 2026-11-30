#### 目录说明

| 目录名称 | 备注                  |
| -------- | --------------------- |
| model    | 数据库生成的model代码 |

当前目录存放所有app的内部的公共代码库，后续新增的代码需要持续记录

#### 对于model的定义相关说明

- **model文件地址:** `./models.go`
- **model字段定义:**`type Models struct`用于定义新增的每一个model类型字段，字段名和model类型名称一致。
- **model初始化:**`func (m *Models) generate()`用于初始化每一个model对应的字段，格式一般为 `xxxModel: <包名称>.NewxxxModel(m.conn),`。
- **model生成命令:**`goctl model mysql datasource -url <数据库连接地址dsn> -table "<数据表名称>" -dir "./model"`,`-dir`也可以设置model下的子目录，字段定义和初始化对齐引用路径。
