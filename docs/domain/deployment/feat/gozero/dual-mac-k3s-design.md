# 两台 Mac mini 的 K3s 部署方案

## 主机与节点

| 物理机 | 已核对的环境 | 拟分配的虚拟机 | 工作负载 |
| --- | --- | --- | --- |
| `macm4` | Apple arm64，10 核、16 GiB，内置盘可用约 108 GiB，已安装 Lima | 控制平面，4 vCPU、6 GiB、48 GiB 稀疏磁盘 | K3s server、MySQL、Redis、sys |
| 当前 Mac | Apple arm64，8 核、16 GiB，系统盘可用约 4.4 GiB，「工作」外接 APFS SSD 可用约 180 GiB | 工作节点，2 vCPU、3 GiB、24 GiB 稀疏磁盘 | K3s agent、client、admin、job、scheduler |

在两个宿主机上分别创建独立的 Lima Linux 虚拟机。拟将本机的节点磁盘和镜像下载缓存放入 `/Volumes/工作/k3s-microservice/`。工作节点依赖此卷持续挂载。本机 Docker Desktop 正在运行业务容器，远端 kubeconfig 已有 `kind-kind` 上下文。为新集群使用独立的 kubeconfig，并在部署命令中显式指定。

## 节点通信

两台宿主机分属不同的局域网，已通过 Tailscale 完成 SSH 登录。计划在两台 Linux 虚拟机间建立点对点 WireGuard 网络，由远端宿主机在其 Tailscale 地址转发专用 UDP 端口。本机工作节点主动发起握手。两端仅将对端节点地址路由到隧道，并在验证隧道双向可达、MTU 能承载 Pod 流量后，将节点 IP 和 Flannel 接口绑定到隧道。通过私网管理 Kubernetes，HTTP 服务沿用 ClusterIP，验收访问使用本机回环端口转发。

## 相对现有部署的变更

仓库 `deploy/k8s/` 已覆盖两台可互通的 Linux 主机。本次补充 macOS 上的 Linux 节点、跨网段连接、磁盘位置和工作负载调度。部署时按主机角色设置节点标签，在首次创建 PVC 前指定数据库 Pod 的节点，以便 local-path 数据存放在远端内置盘。控制平面或其内置盘故障会影响集群管理与有状态服务，两节点方案提供单控制平面。

沿用现有镜像定义、服务名、端口和 Secret 生成逻辑。在远端构建带唯一版本标签的 Linux arm64 镜像，直接导入两个节点的 K3s containerd。项目镜像仅在这两台机器间传输。数据库在新 PVC 上用仓库现有 Atlas schema 初始化。

预检中，远端访问 GitHub Releases、Ubuntu 镜像站及 Docker Hub 出现超时，本机可以连接这三个服务。部署时可在本机外接卷暂存官方 Linux 和 K3s 发布文件，核对官方校验值后通过 SSH 传给远端。容器镜像在可联网的一侧按 arm64 拉取并传输。实际下载与导入在部署阶段验证。

| 接口或结构 | 变更 |
| --- | --- |
| HTTP 方法、路由和字段，RPC 契约 | 无 |
| 数据库表、字段和索引 | 无 |

## 部署与验收顺序

1. 核对外接卷挂载，创建专用目录和虚拟机。验证宿主机到虚拟机的端口转发以及两个 Linux 节点间的双向通信。
2. 安装同版本 K3s server 与 agent。核对节点名称、私网 IP、架构及 `Ready` 状态。
3. 导入应用镜像，创建独立命名空间、部署凭据和节点调度配置。等待两个 StatefulSet 和五个 Deployment 就绪，核对每个 Pod 所在节点以及 PVC/PV 绑定。
4. 从本机验证用户端 HTTP 响应。从工作节点上的 Pod 验证控制平面节点上的 Service DNS 与实际请求，分别验证 MySQL、Redis 及任务服务运行状态。将实际节点信息和访问方式回填至需求文档。
