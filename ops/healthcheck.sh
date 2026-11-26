#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
ENV_FILE=${ENV_FILE:-$ROOT/deploy/.env}
[ -f "$ENV_FILE" ] || ENV_FILE="$ROOT/deploy/.env.example"
docker compose -f "$ROOT/deploy/docker-compose.yml" --env-file "$ENV_FILE" ps
curl -fsS http://127.0.0.1:8888/api/health
printf '\n考生容器：\n'
docker ps --filter label=exam.managed=true --format '{{.Names}}\t{{.Status}}'