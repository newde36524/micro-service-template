#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 || $# -gt 2 || ! ${1##*/} =~ ^[^:@]+:[^:@]+$ || ${1##*:} == latest ]]; then
  echo "用法：$0 <registry/project/image:tag> [platforms]" >&2
  exit 2
fi

dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
docker buildx build --platform "${2:-linux/amd64,linux/arm64}" \
  --file "$dir/Dockerfile" --tag "$1" --push "$dir/../.."
