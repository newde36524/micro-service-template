# 两台 Mac mini 部署 Kubernetes

在当前 Mac 和 SSH 主机 `macm4` 上分别运行一个 Linux 节点，组成同一套 K3s 集群，在其中部署当前项目。复用仓库的 Kubernetes 清单，在两个节点间验证真实业务通信。

## 验收条件

- 核对两台物理机上各自的虚拟机与 Kubernetes 节点。两个节点同时为 `Ready`。
- 五个应用均达到期望副本数。MySQL 和 Redis 的持久卷均为 `Bound`，数据库查询和 Redis 读写通过。
- 从本机访问 `GET /v1/helloworld`，核对业务响应。将 client 与 sys 放在不同物理机上，请求 `GET /v1/demo/ping?ping=dual-mac`，检查响应中 `pong` 等于 `dual-mac`，验证跨节点 RPC。
- 记录管理集群所用的上下文、访问应用的方法、数据位置和运行依赖。SSH 密码、集群令牌、数据库密码及私钥仅用于部署环境。

## 实际部署与验收

- K3s `v1.37.3+k3s1`。`macm4` 的 `ms-server` 使用 `10.213.37.1`，当前 Mac 的 `ms-worker` 使用 `10.213.37.2`。两节点均为 `Ready`。
- 命名空间 `microservice` 部署提交 `9574c4f81419`。工作区中正在编辑的 governance 功能有编译错误，发布从该提交的隔离副本构建。镜像在本机编译和打包后通过 SSH 传输，两端使用同一镜像。
- 五个 Deployment 和两个 StatefulSet 已就绪。两个 PVC 均绑定至 `ms-server`，数据在该虚拟机的 `/var/lib/rancher/k3s/storage/`。MySQL 查询确认存在 `demo_user`，Redis 的带 TTL 写入与读取通过，job 日志确认消费了 scheduler 投递的演示任务。
- `GET /v1/helloworld` 返回 `hello world`。`GET /v1/demo/ping?ping=dual-mac` 返回 `pong=dual-mac`，并在 `macm4` 的 sys 日志中确认收到请求。

## 管理与恢复访问

```bash
export KUBECONFIG="$HOME/.kube/dual-mac-k3s.yaml"
"$HOME/.local/bin/kubectl-dual-mac" get nodes
"$HOME/.local/bin/kubectl-dual-mac" -n microservice port-forward --address=127.0.0.1 svc/client 19002:9002
```

保持端口转发进程运行，然后访问 `http://127.0.0.1:19002/v1/helloworld`。两台 Mac 重启后，先确认 Tailscale 可用、外接「工作」盘已挂载，再按需启动节点。

```bash
ssh skz@macm4 'LIMA_HOME="$HOME/k3s-microservice/lima" /opt/homebrew/bin/limactl start ms-server'
LIMA_HOME=/Volumes/工作/k3s-microservice/lima /Volumes/工作/k3s-microservice/lima-tools/bin/limactl start ms-worker
```

虚拟机内的 WireGuard 和 K3s 由 systemd 自动启动。集群管理及用户服务依赖这两台 Mac 保持运行，控制平面和数据库均为单实例。
