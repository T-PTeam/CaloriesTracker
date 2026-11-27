#!/usr/bin/env bash
set -euo pipefail

ACTION="${1:-}"
TARGET_URL="${2:-}"

if [[ "$ACTION" != "dump" && "$ACTION" != "restore" ]]; then
  echo "Usage: ./scripts/pg-dump-restore.sh dump [output.sql]"
  echo "       ./scripts/pg-dump-restore.sh restore 'postgres://user:pass@host:25060/calories?sslmode=require'"
  exit 1
fi

if [[ "$ACTION" == "dump" ]]; then
  OUT="${TARGET_URL:-calories-tracker.sql}"
  docker compose -p calories-tracker -f docker-compose.prod.yml exec -T postgres \
    pg_dump -U "${POSTGRES_USER:-calories}" -d "${POSTGRES_DB:-calories}" --no-owner --no-acl > "$OUT"
  echo "Wrote $OUT"
  exit 0
fi

if [[ -z "$TARGET_URL" || ! -f calories-tracker.sql ]]; then
  echo "Need calories-tracker.sql in the current directory and a target DATABASE_URL"
  exit 1
fi

psql "$TARGET_URL" -v ON_ERROR_STOP=1 -f calories-tracker.sql
echo "Restore finished. Point DATABASE_URL at the managed database and redeploy."
