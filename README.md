# Calories Tracker

Telegram bot + Go backend + OpenAI meal parser + PostgreSQL + React analytics dashboard.

## Environments

| Environment | DB | API | Web |
|-------------|----|-----|-----|
| **Dev Mac** | Docker Postgres (`docker-compose`) on `localhost:5432` | `go run ./cmd/bot` on `:8080` | Vite on `:5173` |
| **Droplet** | Docker Postgres (internal network) | Docker `api` service | Docker `web` (nginx) on port 80 |

Mac and droplet each have **their own** Postgres volume. They do not share data.

## Multi-user flow

1. Anyone can message the Telegram bot (no allowlist).
2. Bot stores meals per Telegram user.
3. User sends `/start` → gets a 6-digit code (15 min).
4. Register on the website with email, password, and that code.
5. Login → JWT session → analytics only for that user.

## Prerequisites

- Go 1.22+
- Node.js 20+
- Docker
- OpenAI API key
- Telegram bot token from [@BotFather](https://t.me/BotFather)

## Dev Mac (Docker DB)

```bash
cp .env.example .env
cp web/.env.example web/.env
```

Fill `OPENAI_API_KEY`, `TELEGRAM_BOT_TOKEN`, `API_SECRET` (and optional `JWT_SECRET`). Default model is `gpt-4o` (~$3.5–5/month for personal logging).

```bash
make db-up
make run
make web-dev
```

Health: `GET http://localhost:8080/api/health`  
Dashboard: `http://localhost:5173` → register/login

For local Telegram webhook testing, tunnel the Mac (`ngrok http 8080`) and set webhook to that URL.

## Droplet (DigitalOcean)

From your Mac (SSH key must already work on the droplet):

SSH hosts (already in `~/.ssh/config`): `ssh calories` → `142.93.168.81`, `ssh cashnova` → old shared box.

**Port 22 must be open** on the droplet (DigitalOcean → Networking → Firewalls → allow SSH, or no firewall blocking 22). Add your public key (`~/.ssh/cashnova_do.pub` or `id_ed25519.pub`) when creating the droplet / via Recovery Console → `~/.ssh/authorized_keys`.

```bash
# copy live secrets from the OLD shared box once, then deploy to the NEW calories droplet
scp cashnova:/opt/calories-tracker/.env .env.droplet
# edit .env.droplet URLs for the new host if needed, then:
make deploy
```

`make deploy` builds the Linux binary + web assets on your Mac, then the droplet only packages images (no 15‑min remote compile). Use `make deploy-remote-build` only if you must compile on the server.

Defaults: SSH host `calories` (`142.93.168.81`), remote dir `/opt/calories-tracker`.

Stack: Postgres + Redis + API + nginx web (`docker-compose.prod.yml`, default `WEB_PORT=8088`).

- Dashboard: `http://142.93.168.81:8088/`
- Health: `http://142.93.168.81:8088/api/health`

Telegram **requires HTTPS** for webhooks. Point a domain at the droplet, put TLS in front (Caddy/Nginx + Let’s Encrypt), then:

```bash
make set-webhook URL=https://YOUR_DOMAIN/telegram/webhook
```

Until HTTPS is ready, the website can work on HTTP, but the bot will not receive updates via webhook.
## API

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/api/health` | none | Liveness + DB ping |
| POST | `/telegram/webhook` | Telegram | Bot updates |
| POST | `/api/auth/register` | none | email + password + link_code |
| POST | `/api/auth/login` | none | email + password → JWT |
| GET | `/api/auth/me` | Bearer JWT | Current user |
| GET | `/api/stats/summary?from=&to=` | Bearer JWT | Totals + daily series |
| GET | `/api/stats/micros?from=&to=` | Bearer JWT | Daily micronutrients vs targets |
| GET | `/api/advice/latest` | Bearer JWT | Latest nightly nutrition advice |
| GET | `/api/profile` | Bearer JWT | Body metrics, goal plan, micro targets |
| PATCH | `/api/profile` | Bearer JWT | Save profile (refreshes micro targets) |
| GET | `/api/meals?from=&to=&limit=` | Bearer JWT | Recent meals |
| GET | `/api/body/status` | Bearer JWT | Google Fit / Apple Health connection status |
| GET/POST/DELETE | `/api/body/measurements` | Bearer JWT | Body weight / composition history |
| GET | `/api/health/google/connect` | Bearer JWT | Start Google Fit OAuth |
| GET | `/api/health/google/callback` | none | OAuth redirect (browser) |
| POST | `/api/health/google/sync` | Bearer JWT | Pull weight / body fat from Google Fit |
| POST | `/api/health/apple/enable` | Bearer JWT | Create Apple Health Shortcuts webhook token |
| POST | `/api/health/apple/ingest` | Bearer webhook token | Ingest measurement from iOS Shortcut |

Goal plans: **Cut** (−15% TDEE), **Lean bulk** (+10%), **Maintain**, **Aggressive bulk** (+20%).

### Body measurements (Tefal / Goodvibes)

Goodvibes can sync to **Google Fit** and **Apple Health**. There is no public Tefal API.

1. **Google Fit** — create a Google Cloud OAuth Web client, enable the Fitness API, set redirect to `GOOGLE_OAUTH_REDIRECT_URL`, put `GOOGLE_OAUTH_CLIENT_ID` / `GOOGLE_OAUTH_CLIENT_SECRET` in `.env`, then use **Connect Google** on the dashboard. New Fitness API projects may be restricted (API retires end of 2026); if Cloud blocks signup, use Apple webhook or manual entry.
2. **Apple Health** — enable the webhook in the UI, then an iOS Shortcut POSTs `{ "weight_kg": 74.5, "body_fat_pct": 18.2, "recorded_at": "..." }` with `Authorization: Bearer <token>` to `/api/health/apple/ingest`.

The API process runs Kyiv-time jobs: **21:00** meal-log reminder (opt-out in profile), **00:10** yesterday’s advice + micro-target refresh (also sent on Telegram), and **07:00** Google Fit body sync.

Ambiguous Telegram meals get inline clarification buttons (grams, portion size, brand, dose — not invented values). The bot keeps asking one missing detail at a time until the meal is clear, including vitamins/supplements. Deploy to the droplet from your machine (`make deploy`); this workspace does not SSH to the host.

## Project layout

```
cmd/bot/                 process entry
internal/config/         env config
internal/domain/         pure domain types
internal/parser/         OpenAI client + validation
internal/service/        use-cases (meals + auth)
internal/storage/postgres/
internal/telegram/       webhook + sendMessage
internal/httpapi/        REST for auth + analytics
internal/scheduler/      Kyiv 21:00 reminders + 00:10 advice
migrations/
web/                     React analytics + auth UI
Dockerfile               API image (droplet)
docker-compose.yml       Mac: Postgres only
docker-compose.prod.yml  Droplet: postgres + api + web
```

## Tests

```bash
go test ./...
cd web && npm run build
cd web && npm run prettier:fix
```
