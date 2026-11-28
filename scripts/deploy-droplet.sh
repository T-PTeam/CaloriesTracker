#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

HOST="${DROPLET_HOST:-calories}"
USER="${DROPLET_USER:-root}"
REMOTE_DIR="${DROPLET_DIR:-/opt/calories-tracker}"
SSH_KEY="${DROPLET_SSH_KEY:-}"
ENV_FILE="${DROPLET_ENV_FILE:-}"
MODE="${DEPLOY_MODE:-prebuilt}"

SSH_OPTS=(-o StrictHostKeyChecking=accept-new -o IdentitiesOnly=yes)
if [[ -z "$SSH_KEY" ]]; then
  if [[ -f "$HOME/.ssh/cashnova_do" ]]; then
    SSH_KEY="$HOME/.ssh/cashnova_do"
  elif [[ -f "$HOME/.ssh/id_ed25519" ]]; then
    SSH_KEY="$HOME/.ssh/id_ed25519"
  fi
fi
if [[ -n "$SSH_KEY" && -f "$SSH_KEY" ]]; then
  SSH_OPTS+=(-i "$SSH_KEY")
fi

# Prefer ssh Host alias (see ~/.ssh/config Host calories) when HOST has no dots.
ssh_target() {
  if [[ "$HOST" == *.* ]]; then
    printf '%s@%s' "$USER" "$HOST"
  else
    printf '%s' "$HOST"
  fi
}

ssh_cmd() {
  ssh "${SSH_OPTS[@]}" "$(ssh_target)" "$@"
}

echo "Deploying to $(ssh_target):${REMOTE_DIR} (mode=${MODE})"
echo "Leaving other projects (e.g. cashnove) untouched."

if [[ -z "$ENV_FILE" ]]; then
  if [[ -f .env.droplet ]]; then
    ENV_FILE=.env.droplet
  elif [[ -f .env ]]; then
    ENV_FILE=.env
  else
    echo "Missing .env.droplet or .env — create from .env.prod.example first."
    exit 1
  fi
fi

if grep -qE 'sk-your-openai-key|123456:replace-me|replace-with-strong' "$ENV_FILE"; then
  echo "Refusing deploy: ${ENV_FILE} still has placeholder secrets."
  echo "Copy live secrets first:"
  echo "  scp $(ssh_target):${REMOTE_DIR}/.env .env.droplet"
  echo "  # or from the old CashNova box: scp cashnova:/opt/calories-tracker/.env .env.droplet"
  exit 1
fi

env_get() {
  local key="$1"
  local fallback="${2:-}"
  local value
  value="$(grep -E "^${key}=" "$ENV_FILE" | tail -n1 | cut -d= -f2- || true)"
  if [[ -z "$value" ]]; then
    printf '%s' "$fallback"
  else
    printf '%s' "$value"
  fi
}

COMPOSE_FILES=(-f docker-compose.prod.yml)

if [[ "$MODE" == "prebuilt" ]]; then
  echo "Building linux binary and web assets on this machine…"
  GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bot ./cmd/bot

  VITE_API_BASE_URL="$(env_get VITE_API_BASE_URL "")"
  VITE_SENTRY_DSN="$(env_get VITE_SENTRY_DSN "")"
  VITE_GA_MEASUREMENT_ID="$(env_get VITE_GA_MEASUREMENT_ID "")"
  VITE_SUPPORT_EMAIL="$(env_get VITE_SUPPORT_EMAIL support@calories.fittracker.store)"
  VITE_TELEGRAM_BOT_URL="$(env_get VITE_TELEGRAM_BOT_URL "")"

  (
    cd web
    VITE_API_BASE_URL="$VITE_API_BASE_URL" \
      VITE_SENTRY_DSN="$VITE_SENTRY_DSN" \
      VITE_GA_MEASUREMENT_ID="$VITE_GA_MEASUREMENT_ID" \
      VITE_SUPPORT_EMAIL="$VITE_SUPPORT_EMAIL" \
      VITE_TELEGRAM_BOT_URL="$VITE_TELEGRAM_BOT_URL" \
      npm run build
  )

  COMPOSE_FILES+=(-f docker-compose.prebuilt.yml)
fi

TARGET="$(ssh_target)"
ssh_cmd "mkdir -p '${REMOTE_DIR}'"

RSYNC_SSH="ssh ${SSH_OPTS[*]}"
RSYNC_EXCLUDES=(
  --exclude '.git'
  --exclude 'web/node_modules'
  --exclude '.cursor'
  --exclude '.env'
  --exclude '.env.droplet'
  --exclude '*.test'
)
if [[ "$MODE" != "prebuilt" ]]; then
  RSYNC_EXCLUDES+=(--exclude 'web/dist' --exclude 'bot')
fi

rsync -az --delete \
  "${RSYNC_EXCLUDES[@]}" \
  -e "$RSYNC_SSH" \
  ./ "${TARGET}:${REMOTE_DIR}/"

scp "${SSH_OPTS[@]}" "$ENV_FILE" "${TARGET}:${REMOTE_DIR}/.env"

COMPOSE_ARGS="${COMPOSE_FILES[*]}"

ssh_cmd "bash -s" <<EOF
set -euo pipefail
cd '${REMOTE_DIR}'

if ! command -v docker >/dev/null 2>&1; then
  curl -fsSL https://get.docker.com | sh
  systemctl enable --now docker
fi

if ! docker compose version >/dev/null 2>&1; then
  echo 'Docker Compose plugin is required'
  exit 1
fi

if [[ ! -f /swapfile ]]; then
  fallocate -l 2G /swapfile || dd if=/dev/zero of=/swapfile bs=1M count=2048
  chmod 600 /swapfile
  mkswap /swapfile
  swapon /swapfile
elif ! swapon --show | grep -q /swapfile; then
  swapon /swapfile || true
fi

docker compose -p calories-tracker ${COMPOSE_ARGS} build web
docker compose -p calories-tracker ${COMPOSE_ARGS} build api
docker compose -p calories-tracker ${COMPOSE_ARGS} up -d --force-recreate
docker compose -p calories-tracker ${COMPOSE_ARGS} ps
EOF

WEB_PORT="$(env_get WEB_PORT 8088)"

echo
echo "App should be at http://${HOST}:${WEB_PORT}/"
echo "Set Telegram webhook (HTTPS required by Telegram):"
echo "  make set-webhook URL=https://YOUR_DOMAIN/telegram/webhook"
echo "If you only have the IP for now, put a domain on this droplet and terminate TLS (Caddy/Nginx + Let's Encrypt)."
