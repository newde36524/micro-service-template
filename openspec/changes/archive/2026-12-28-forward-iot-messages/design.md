## Context
当前合法上行功能码为注册和心跳，心跳正文为空。既有注册消息 key 为空。Sys 已在 18080 注册。

## Goals / Non-Goals
每条合法上行消息独立转发并打印。HTTP 接口、路由、字段及数据库表、字段和索引均不变，无迁移。无下行投递、落库或新 RPC 进程。

## Decisions
- listener 在逐帧校验、应答和注册绑定成功后统一投递，使用连接绑定 ID 和原始上行 Packet，保持空正文、上行方向与现有 JSON 字段。入队错误沿用断连策略。
- apps/iot 使用 iot.go、etc/iot.yaml、internal/config、svc、handler、logic。通过 go-zero 配置及服务生命周期管理 go-queue/kq，DevServer 使用 6067。默认 broker 为 127.0.0.1:9092，组 iot，首次从最早可用位置消费，后续从已提交位置恢复。
- 单消费者单处理协程，ForceCommit=false。当前消息 RPC 失败时限速重试，成功再返回，停机可取消重试且不越过失败消息提交。避免依赖 kq 单次返回错误后自动重投。
- ServiceContext 通过 SysRPC.Target 直连 127.0.0.1:18080，使用生成客户端传递消息上下文。扩展 apps/sys/proto/sys.proto，Sys.PrintIotMessage 请求含 string key = 1 和 bytes value = 2，响应为空消息。保留 Ping。服务端 logic 用 logx 输出转义的 key 和原文，兼容历史空 key。

## Risks / Trade-offs
- RPC 中断将阻塞后续消费。RPC 成功后提交失败可能重复打印。Kafka 生产仍为异步，TCP 应答不保证最终送达。
- 心跳频率影响日志量，日志包含设备标识和帧内容。sys 默认写文件。先部署 sys，再启动 iot 和更新 listener。
