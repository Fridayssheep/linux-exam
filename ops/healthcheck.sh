#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/.." && pwd)
docker compose -f "$ROOT/deploy/docker-compose.yml" ps
curl -fsS http://127.0.0.1:8888/api/health
printf '\n考生容器：\n'
docker ps --filter label=exam.managed=true --format '{{.Names}}\t{{.Status}}'