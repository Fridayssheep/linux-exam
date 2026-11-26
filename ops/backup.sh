#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
ENV_FILE=${ENV_FILE:-$ROOT/deploy/.env}
[ -f "$ENV_FILE" ] || ENV_FILE="$ROOT/deploy/.env.example"
OUT=${1:-"$ROOT/backups/$(date +%Y%m%d-%H%M%S)"}
mkdir -p "$OUT"
bash "$ROOT/ops/audit/export-mapping.sh" "$OUT/container-mapping.csv"
docker compose -f "$ROOT/deploy/docker-compose.yml" --env-file "$ENV_FILE" exec -T mysql sh -c 'exec mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" exam' > "$OUT/exam.sql"
printf '备份完成：%s\n' "$OUT"