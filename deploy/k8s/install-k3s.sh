#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 || ( $1 != server && $1 != agent ) || -z $2 ]]; then
  echo "用法：sudo $0 <server|agent> <控制平面私网 IP 或 DNS>" >&2
  exit 2
fi

if [[ $EUID -ne 0 ]]; then
  echo "请在目标 Linux 主机上使用 sudo 执行。" >&2
  exit 2
fi

role=$1
server=$2
if [[ $role == agent ]]; then
  if [[ -z ${K3S_TOKEN:-} ]]; then
    read -rsp "K3s agent token: " K3S_TOKEN
    echo
  fi
  : "${K3S_TOKEN:?请输入控制平面生成的 agent token}"
  export K3S_TOKEN
fi

installer=$(mktemp)
trap 'rm -f "$installer"' EXIT
curl -fsSL https://get.k3s.io -o "$installer"
if [[ $role == server ]]; then
  INSTALL_K3S_EXEC=server sh "$installer" --tls-san "$server" --disable traefik --disable servicelb
else
  K3S_URL="https://$server:6443" INSTALL_K3S_EXEC=agent sh "$installer"
fi
