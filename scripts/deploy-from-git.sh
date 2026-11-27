#!/usr/bin/env bash
set -euo pipefail

REMOTE_DIR="${REMOTE_DIR:-/opt/calories-tracker}"
BRANCH="${BRANCH:-main}"

cd "${REMOTE_DIR}"
git config --global --add safe.directory "${REMOTE_DIR}" || true

if [[ ! -d .git ]]; then
  echo "No git repo in ${REMOTE_DIR}. Clone once first."
  exit 1
fi

test -f .env
git fetch origin "${BRANCH}"
git checkout -B "${BRANCH}" "origin/${BRANCH}"

export SENTRY_RELEASE="$(git rev-parse --short HEAD)"
docker compose -p calories-tracker -f docker-compose.prod.yml build api web
docker compose -p calories-tracker -f docker-compose.prod.yml up -d redis
docker compose -p calories-tracker -f docker-compose.prod.yml up -d --force-recreate api web
docker compose -p calories-tracker -f docker-compose.prod.yml ps
curl -sS http://127.0.0.1:8088/api/health || true
echo
git log -1 --oneline
