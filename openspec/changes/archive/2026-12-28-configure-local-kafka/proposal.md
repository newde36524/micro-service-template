## Why
宿主机无法解析本地 broker 通告的 kafka 主机名，初始化主题与 listener 配置也不一致。
## What Changes
将本地 Kafka 通告地址设为 127.0.0.1:9092，预建主题改为 listener-topic。
## Capabilities
### Modified Capabilities
- `tcp-queue`：本地开发环境提供可直接使用的注册消息主题。
## Impact
仅修改本地 Compose，不改变消息格式或主动删除已有主题。
