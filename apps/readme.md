#### 当前目录说明

当前是基础项目分类，如果后续新增项目，那么需要更新表格记录项目用途。

| 项目名称  | 名称         | 功能                             |
| --------- | ------------ | -------------------------------- |
| client    | 客户端       | 提供用户API                      |
| admin     | 后台管理     | 提供管理员后台API                |
| sys       | 系统核心服务 | 作为内部多端调用的核心服务       |
| [listener](listener/README.md) | TCP 服务 | 接收设备上行帧并投递 Kafka |
| [iot](iot/README.md) | 设备消息消费服务 | 订阅 Kafka 并调用 sys 打印上行消息 |
| scheduler | 定时调度服务 | 提供后端系统定时任务的能力       |
| job       | 任务服务     | 提供定时任务或异步事件的代码注册 |

#### 依赖流程图

```mermaid
flowchart LR
    listener -- Kafka --> iot
    iot -- RPC --> sys
    client -- RPC --> sys
    admin -- RPC --> sys
    client -- 异步任务 --> job
    job -- RPC --> sys
    scheduler -- 定时任务调度 --> job
```
