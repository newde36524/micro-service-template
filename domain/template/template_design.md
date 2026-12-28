# 模板早期需求记录

当前项目是基于go-zero框架，使用redis、mysql、kafka中间件来实现的后端项目模板。

以下是初始需求清单，保留用于追溯。当前可运行的服务与接口见[应用索引](../../apps/readme.md)。登录和用户信息见 [client](../../apps/client/readme.md)，当前设备服务使用 [TCP](../../apps/listener/README.md)，Redis 锁封装见 [common](../../common/readme.md)。

## 原始需求

1. `client`项目中新增用户登录接口，返回JWT实现
2. 提供一个JWT数据解析接口，返回具体信息
3. 新增websocket示例，实现echo服务，回复用户发送的任何内容
4. 实现基于go-zero、redis、asynq来实现分布式锁
