建连时将远端地址转换为字符串存入 ConnState，缺失时使用空字符串。ConnContext.RemoteAddr 和 idleTimer 共用该快照。连接表、超时版本、HTTP 路由与字段、RPC、数据库均保持不变。
