#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 || $# -gt 2 || ! ${1##*/} =~ ^[^:@]+:[^:@]+$ || ${1##*:} == latest ]]; then
  echo "用法：$0 <registry/project/image:tag> [namespace]" >&2
  exit 2
fi

dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
namespace=${2:-microservice}
umask 077
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
python3 "$dir/render.py" "$work" "$1" "$namespace"

if [[ ${RENDER_ONLY:-0} == 1 ]]; then
  kubectl kustomize "$work"
  exit
fi

if ! kubectl get namespace "$namespace" >/dev/null; then
  kubectl create namespace "$namespace"
fi

kubectl apply --server-side --field-manager=microservice-deploy -k "$work"
for resource in statefulset/mysql statefulset/redis deployment/sys deployment/client \
                deployment/admin deployment/job deployment/scheduler; do
  kubectl -n "$namespace" rollout status "$resource" --timeout=300s
done
kubectl -n "$namespace" get pods,services,pvc
