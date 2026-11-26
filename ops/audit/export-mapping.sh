#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
ENV_FILE=${ENV_FILE:-$ROOT/deploy/.env}
[ -f "$ENV_FILE" ] || ENV_FILE="$ROOT/deploy/.env.example"
OUT=${1:-"$ROOT/ops/audit/mappings/$(date +%Y%m%d-%H%M%S).csv"}
mkdir -p "$(dirname "$OUT")"

docker compose -f "$ROOT/deploy/docker-compose.yml" --env-file "$ENV_FILE" exec -T mysql sh -c 'exec mysql -uroot -p"$MYSQL_ROOT_PASSWORD" --batch --raw exam' <<'SQL' > "$OUT"
SELECT c.container_id, c.docker_id, c.docker_name, c.tier, u.id, u.username, c.status, c.created_at, c.updated_at
FROM container c JOIN user u ON u.id=c.user_id ORDER BY c.id;
SQL

CG_OUT="${OUT%.csv}.cgroup.csv"
printf 'cgroup_id\tdocker_name\tusername\n' > "$CG_OUT"
# 尽力而为：从 docker inspect / cgroupfs 建立 cgroup id -> 选手映射。
while IFS=$'\t' read -r container_id docker_id docker_name tier user_id username status created updated; do
  [ "$docker_name" = "docker_name" ] && continue
  [ -n "$docker_name" ] || continue
  full_id="$docker_id"
  if [ -z "$full_id" ]; then
    full_id=$(docker inspect -f '{{.Id}}' "$docker_name" 2>/dev/null || true)
  fi
  [ -n "$full_id" ] || continue
  cg_path=$(find /sys/fs/cgroup -maxdepth 6 -type d -name "*${full_id}*" -print -quit 2>/dev/null || true)
  [ -n "$cg_path" ] || continue
  cg_id=$(stat -c '%i' "$cg_path" 2>/dev/null || true)
  [ -n "$cg_id" ] || continue
  printf '%s\t%s\t%s\n' "$cg_id" "$docker_name" "$username" >> "$CG_OUT"
done < "$OUT"

printf '容器↔用户映射：%s\n' "$OUT"
printf 'cgroup↔用户映射：%s\n' "$CG_OUT"