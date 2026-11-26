#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
TOKEN=${ADMIN_TOKEN:?请设置 ADMIN_TOKEN}
ID=${1:?用法：reset-container.sh <container 数据库 ID>}
curl -fsS -X POST -H "X-Admin-Token: ${TOKEN}" "http://127.0.0.1:8888/api/admin/containers/${ID}/reset"