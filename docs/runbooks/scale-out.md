# Scale-out and secret rotation

One app, two droplets, managed Postgres, managed Redis. JWT stays in the browser. Redis is only for shared rate limits and the scheduler lock (`lock:scheduler`).

## Rotate leaked secrets

On the droplet `.env` only (never commit it), replace `OPENAI_API_KEY`, `TELEGRAM_BOT_TOKEN`, `API_SECRET`, and `JWT_SECRET`. Then:

```bash
cd /opt/calories-tracker
docker compose -p calories-tracker -f docker-compose.prod.yml up -d --force-recreate api
make set-webhook URL=https://calories.fittracker.store/telegram/webhook
```

`set-webhook` sends `secret_token` derived from `API_SECRET`. The API rejects webhook calls without `X-Telegram-Bot-Api-Secret-Token`.

## Managed Postgres

1. Create a DigitalOcean Managed Postgres cluster in `fra1`.
2. On the current droplet, from `/opt/calories-tracker`:

```bash
./scripts/pg-dump-restore.sh dump calories-tracker.sql
```

3. Restore into the managed database (install `psql` locally or on the droplet):

```bash
./scripts/pg-dump-restore.sh restore 'postgres://USER:PASSWORD@HOST:25060/calories?sslmode=require'
```

4. Set `DATABASE_URL` in `.env` to that URL. Compose uses it instead of the local Postgres service.
5. Redeploy. Confirm `GET /api/health` and that existing meals still list.
6. Leave the old Docker volume in place until that check passes. Do not start a second local Postgres.

## Managed Redis and a second droplet

1. Create Managed Redis in `fra1` (or keep the compose `redis` service on one node only while you have a single droplet).
2. Set `REDIS_URL` on every API node. If Redis is down at boot, the API exits.
3. Clone the repo on droplet B the same way as droplet A (`scripts/deploy-from-git.sh`). Same `.env`, no second database volume.
4. Put a DigitalOcean Load Balancer in front of both droplets. Health check: `GET /api/health` on the web port. Point `calories.fittracker.store` and the Telegram webhook at the load balancer.
5. Only one scheduler tick runs: `SET lock:scheduler NX EX 25`.

Sentry (`SENTRY_DSN`, `VITE_SENTRY_DSN`) and GA4 (`VITE_GA_MEASUREMENT_ID`) are optional. The web image bakes Vite variables at build time, so set them in `.env` before `docker compose build web`. Google Analytics loads only after the visitor accepts cookies.

## What this is not

This is not Kubernetes. If Sentry shows CPU or OpenAI latency, resize a droplet or add a third API node behind the same balancer.
