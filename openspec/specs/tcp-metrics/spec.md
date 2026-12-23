# tcp-metrics Specification

## Purpose

为设备接入服务提供可观测的在线连接数、收包累计值和每秒收包速率，让开发人员在 Grafana 核对设备上下线及心跳负载，并能识别监控采集异常。

## Requirements

### Requirement: 在线连接
系统 SHALL 用 listener_tcp_connections 表示当前已建立且未关闭的 TCP 连接数，包含待注册连接。

#### Scenario: 连接生命周期
- **WHEN** 两条连接建立，其中一条注册，另一条超时关闭并重复通知关闭
- **THEN** 在线数依次从 0 到 2，注册不改变计数，关闭后保持 1

### Requirement: 上行计数
系统 SHALL 对每个按协议拆出的完整上行帧累计 listener_tcp_packets_received_total。计数从零开始，不含下行数据和应答。

#### Scenario: 分片与粘包
- **WHEN** 注册帧分段到达，后半段与两个心跳一起到达且均处理成功
- **THEN** 首段不计数，补齐后收包计数增加 3

#### Scenario: 处理失败
- **WHEN** 已拆出的完整注册帧因 ID 冲突或写应答失败被拒绝
- **THEN** 收包数增加 1，仅凭非法包头就关闭的连接不额外计包

### Requirement: 指标展示
系统 SHALL 暴露 GET /metrics 并在 Grafana 自动加载在线数、累计收包数和收包 QPS 面板，指标不得以设备 ID、地址或连接编号为标签。

#### Scenario: 持续采集
- **WHEN** Prometheus 已采集到足够样本
- **THEN** Grafana 可显示最近一分钟平均每秒收包数、当前连接及进程累计收包数，进程重启后速率不出现负值

#### Scenario: 抓取失败
- **WHEN** listener 停止且抓取失败
- **THEN** 仪表盘显示采集不可用，便于区分正常零流量

### Requirement: 自然周期收包统计
仪表盘 SHALL 按上海时间显示所选周期的收包增量和历史柱状图，支持 N 分钟、小时、天和自然月，保留进程累计及 QPS。

#### Scenario: 整点与分钟边界
- **WHEN** 14:37 选择每小时或每 5 分钟
- **THEN** 本期分别从 14:00 或 14:35 开始，历史周期互不重叠

#### Scenario: 日历边界
- **WHEN** 上海时间跨越午夜、月初、闰年二月或年初
- **THEN** 按当地日期和真实月长分段，本期只包含边界后的已采集数据

#### Scenario: 计数器重置
- **WHEN** listener 在同一周期内重启
- **THEN** 统计不出现负增量，缺失历史不伪造完整值

### Requirement: 本地历史保留
Prometheus SHALL 使用 90 天保留期并复用原数据卷。

#### Scenario: 配置更新
- **WHEN** 更新已有监控栈
- **THEN** 运行参数显示 90 天，已有历史仍可查询
