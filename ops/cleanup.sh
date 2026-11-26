#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
bash "$ROOT/ops/audit/export-mapping.sh"
docker ps -aq --filter label=exam.managed=true | xargs -r docker rm -f
printf '已删除所有 exam.managed 容器；映射表保存在 %s\n' "$ROOT/ops/audit/mappings/"