#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
OUT=${1:-"$ROOT/ops/audit/mappings/$(date +%Y%m%d-%H%M%S).csv"}
mkdir -p "$(dirname "$OUT")"
docker compose -f "$ROOT/deploy/docker-compose.yml" exec -T mysql sh -c 'exec mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --batch --raw exam' <<'SQL' > "$OUT"
SELECT c.container_id, c.docker_id, c.docker_name, c.tier, u.id, u.username, c.status, c.created_at, c.updated_at
FROM container c JOIN user u ON u.id=c.user_id ORDER BY c.id;
SQL
printf '容器与用户映射已导出：%s\n' "$OUT"