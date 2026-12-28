# 双节点 Kubernetes 部署

采用 K3s，一台 Linux 主机运行控制平面，另一台作为工作节点。默认两台主机都可调度工作负载。应用通过集群内 Service 通信，`client`、`admin` 和 `job` 使用 `sys:18080` 调用 RPC。MySQL 和 Redis 各运行一个实例，数据保存在 K3s 的 `local-path` 卷中。控制平面和存储各有单点，节点故障时需要从备份恢复。

## 部署范围

[镜像构建](Dockerfile)和[配置生成](render.py)仅覆盖 client、admin、sys、job、scheduler。现有清单未部署 listener、iot、Kafka 或 ZooKeeper，不能用这套清单验证设备上行和下发。

注意，当前 [client 配置结构](../../apps/client/internal/config/config.go)包含 ListenerRPC，[客户端初始化](../../apps/client/internal/svc/servicecontext.go)会创建对应客户端，但 render.py 未生成这一项。部署前需核对配置加载及可用的 listener 地址，不能假设 client 已能启动。设备链路的本地验证见 [IoT 运行步骤](../../apps/iot/README.md#本地运行)。

## 安装集群

两台主机使用不同的主机名，并在私网互通。允许工作节点访问控制平面的 TCP 6443，默认 Flannel VXLAN 还需要节点之间互通 UDP 8472。将 `install-k3s.sh` 放到两台主机上，将示例地址换成控制平面的私网地址。

```bash
# 控制平面
sudo ./install-k3s.sh server 10.0.0.10
sudo k3s kubectl get nodes
sudo cat /var/lib/rancher/k3s/server/agent-token

# 工作节点，按提示输入 agent token
sudo ./install-k3s.sh agent 10.0.0.10
```

在控制平面确认两台节点都为 `Ready`。从其他机器管理集群时，安全复制 `/etc/rancher/k3s/k3s.yaml`，将其中的 API 地址改为控制平面的私网地址或 DNS，设置 `KUBECONFIG`，并验证 `kubectl get nodes`。Kubeconfig 和 agent token 均按凭据保管。若要固定版本，在两台机器运行安装脚本时传入同一个官方 `INSTALL_K3S_VERSION`。

## 构建与部署

在仓库根目录执行。部署端需要 Bash、Python 3 和能访问集群的 kubectl。构建端需要 Docker Buildx 及可推送的镜像仓库。默认构建 amd64 和 arm64，两台主机均为 amd64 时可在镜像参数后加 `linux/amd64`。使用私有镜像仓库时，先创建目标命名空间，在其中配置镜像拉取 Secret，并将它绑定到该命名空间的默认 ServiceAccount。

```bash
image=registry.example.com/team/microservice:v1
./deploy/k8s/build.sh "$image"

# 仅首次部署生成，存入安全的凭据管理工具，后续发布复用。
export MYSQL_ROOT_PASSWORD="$(openssl rand -hex 24)"
export MYSQL_PASSWORD="$(openssl rand -hex 24)"
export REDIS_PASSWORD="$(openssl rand -hex 24)"
export CLIENT_JWT_SECRET="$(openssl rand -hex 32)"
export ADMIN_JWT_SECRET="$(openssl rand -hex 32)"

./deploy/k8s/deploy.sh "$image" microservice
```

部署脚本将凭据写入 Kubernetes Secret，并等待 MySQL、Redis 及五个应用就绪。MySQL 仅在空数据卷上按 `atlas/schema.sql` 的导入顺序初始化当前表结构。已有数据库升级需单独审核并应用迁移。更新镜像时使用新标签并复用既有数据库凭据，数据库密码轮换需先在数据库中协调变更。`scheduler` 保持单副本，并采用 `Recreate` 更新。K3s 本地卷绑定节点，应定期备份 MySQL 和 Redis 数据。

## 验证访问

应用默认使用 ClusterIP。可通过端口转发验证用户端 HTTP API，后台服务也可按需转发。

```bash
kubectl -n microservice port-forward svc/client 9002:9002
# 另一个终端
curl -fsS http://127.0.0.1:9002/v1/helloworld
kubectl -n microservice logs deployment/job --tail=30
```

有域名和 TLS 入口后，可为需要外部访问的服务配置 Ingress。应用日志输出到 stdout，现有 Docker Compose 可观测性套件可以独立运行。
