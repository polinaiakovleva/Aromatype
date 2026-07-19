# AromaType

AI-powered personalised fragrance recommendations, built as a Telegram Mini App with
a companion web shop. The user fills a short survey; the backend classifies an aroma
type (Amplifier / Transformer / Refiner / Reactor) using a deterministic,
research-based scoring engine, and an LLM explains the result and matches concrete
fragrances from the catalogue — in Russian, in plain language. The web shop adds
browsing, cart, favourites, checkout, and order payment on top of the same backend
and user accounts.

## Current status

AromaType is in the **customer transition phase** (Assignment 6, Sprint 4/5). The
product is functionally complete and has been reviewed live with the customer
(NeuroLife). Two items are pending on the customer's side before final handover: a
production domain and a production LLM API key — the current deployment uses a
temporary redirect and a personal API key in the meantime. Payment is in mock/test
mode; a real Yookassa integration is implemented and ready to activate once the
customer registers a merchant account. Full detail:
[docs/customer-handover.md](docs/customer-handover.md).

## Access

| | |
|---|---|
| **Telegram bot** | [@aromatype_bot](https://t.me/aromatype_bot) |
| **Web shop** | http://10.93.26.174 |
| **Hosted documentation** | http://aromatype-86047c.pages.pg.innopolis.university |
| **Customer handover status** (access, secrets, transition state) | [docs/customer-handover.md](docs/customer-handover.md) |

Both product access links above should stay reachable for the duration of course
evaluation — see [docs/customer-handover.md](docs/customer-handover.md) for what's
currently deployed and who operates it.

## Contributing

- Making a change? Start at [CONTRIBUTING.md](CONTRIBUTING.md).
- An AI coding agent? Start at [AGENTS.md](AGENTS.md).

## Stack

| Layer | Technology |
|---|---|
| Frontend | React 18, TypeScript, Vite 5 (two trees: Telegram Mini App + web shop) |
| Backend | Go 1.25, Gin |
| Database | PostgreSQL 16 |
| LLM | OpenRouter → GPT-4o-mini |
| Payments | YooKassa (test mode) with a mock provider for demo/testing |
| Reverse proxy | Caddy 2 |
| Containers | Docker, Docker Compose |

## Architecture at a glance

![Deployment view](docs/architecture/deployment-view/deployment-diagram.svg)

Full architecture documentation (static, dynamic, and deployment views, plus ADRs):
[docs/architecture/README.md](docs/architecture/README.md).

## Project structure

```
AromaType/
├── backend/
│   ├── Dockerfile
│   ├── cmd/api/main.go
│   ├── migrations/               # 001_init.sql .. 006_aroma_type_gender.sql
│   ├── integration/               # integration tests, real DB required
│   └── internal/
│       ├── config/
│       ├── domain/                # entities, errors: perfume, cart, order, aroma_type, user
│       ├── infrastructure/        # postgres, llm, telegram, auth, payment (mock + yookassa)
│       ├── transport/http/        # gin handlers, router, DTOs (v1 + web + admin routes)
│       └── usecase/                # business logic
├── frontend/
│   ├── Dockerfile
│   └── src/
│       ├── api/                   # fetch clients
│       ├── components/            # shared UI
│       ├── tma/                   # Telegram Mini App tree (survey → aroma type)
│       ├── web/                   # web shop tree (catalogue, cart, checkout, orders, profile)
│       └── types/
├── docs/                          # maintained architecture, testing, QR, roadmap, handover docs
├── reports/                       # weekly Sprint reports
├── Caddyfile
├── docker-compose.yml             # development
├── prod-compose.yml               # production
├── perfumes.json                  # catalogue seed data
├── .env.example
├── CONTRIBUTING.md                # human contributor workflow
├── AGENTS.md                      # AI agent instructions
└── CLAUDE.md                      # full AI assistant context
```

## Environment variables

Copy `.env.example` to `.env` and fill in all values before starting. Full
descriptions and secret-handling guidance: [docs/customer-handover.md](docs/customer-handover.md#2-environment-variables-configuration-and-secrets).

| Variable | Description |
|---|---|
| `LLM_API_KEY`, `LLM_BASE_URL`, `LLM_MODEL` | OpenRouter credentials and model |
| `TELEGRAM_BOT_TOKEN`, `VITE_TG_BOT_NAME` | Bot token and username from `@BotFather` |
| `ADMIN_SECRET` | Bearer token for `/admin/*` endpoints |
| `DB_USER`, `DB_PASSWORD`, `DB_NAME` | Postgres credentials |
| `JWT_SECRET` | Signs web-shop session tokens (`openssl rand -hex 32`) |
| `WEB_ORIGIN`, `TMA_BASE_URL` | Public URLs for CORS and payment-return redirects |
| `PAYMENT_PROVIDER` | `mock` (default) or `yookassa` |
| `YOOKASSA_SHOP_ID`, `YOOKASSA_SECRET_KEY` | Required only when `PAYMENT_PROVIDER=yookassa` |
| `APP_HOST`, `APP_PORT` | Server IP/domain and public port (production) |

## Local development

**Prerequisites:** Docker, Docker Compose, Go 1.25, Node 20, pnpm.

```bash
# 1. Clone and configure
git clone <repo-url>
cd AromaType
cp .env.example .env
# edit .env and fill in real values — leave TELEGRAM_BOT_TOKEN empty for local
# runs unless you specifically need to test bot behaviour (see AGENTS.md)

# 2. Start services
docker compose up --build -d

# 3. Seed the database (only needed once, or after wiping volumes)
curl -X POST http://localhost/admin/perfumes/bulk \
  -H "Authorization: Bearer $ADMIN_SECRET" \
  -H "Content-Type: application/json" \
  -d @perfumes.json

# 4. Open in browser
open http://localhost
```

To run only the backend locally (no Docker):

```bash
cd backend
DB_HOST=localhost go run ./cmd/api
```

To run only the frontend locally:

```bash
cd frontend
pnpm install
pnpm dev    # http://localhost:5173
```

## Deployment

```bash
# On the server — first deploy
cp .env.example .env
# fill in .env with production values

docker compose -f prod-compose.yml up --build -d

# Seed the database
curl -X POST http://$APP_HOST/admin/perfumes/bulk \
  -H "Authorization: Bearer $ADMIN_SECRET" \
  -H "Content-Type: application/json" \
  -d @perfumes.json
```

Subsequent deploys (no volume wipe needed for ordinary code changes):

```bash
git pull
docker compose -f prod-compose.yml up --build -d
```

Schema changes require a manual migration run or volume recreation — see
[docs/customer-handover.md §3](docs/customer-handover.md#3-setup-deployment-recovery-and-verification-steps)
before wiping data.

## App flow

```
TMA:      / (Welcome) → /survey → /loading → /aroma-type-result
Web shop: / (Home) → /catalog → cart → /checkout → /orders → pay
```

## API reference

Errors return `{ "detail": "..." }`. Full route wiring: `backend/internal/transport/http/router.go`.

### `/api/v1/*` — TMA + public

| Method | Path | Auth |
|---|---|---|
| GET | `/health` | public |
| GET | `/perfumes`, `/perfumes/:id` | public |
| POST | `/survey` | public |
| GET/POST/DELETE | `/cart`, `/cart/:id/increment`, `/cart/:id/decrement` | Telegram `X-Telegram-Init-Data` |
| GET/POST/DELETE | `/favorites`, `/favorites/:id` | Telegram `X-Telegram-Init-Data` |
| POST | `/aroma-type/survey` | Telegram `X-Telegram-Init-Data` |
| GET | `/aroma-type` | Telegram `X-Telegram-Init-Data` |

### `/api/web/*` — web shop

| Method | Path | Auth |
|---|---|---|
| POST | `/auth/telegram` | public (Telegram Login Widget) |
| POST | `/auth/tma` | public (TMA initData → JWT) |
| POST | `/payments/webhook` | public (provider callback) |
| GET/POST/DELETE | `/cart`, `/favorites`, `/orders` and sub-routes | JWT `Authorization: Bearer` |
| POST | `/orders/:id/pay` | JWT `Authorization: Bearer` |
| GET/POST | `/aroma-type`, `/aroma-type/survey` | JWT `Authorization: Bearer` |

### `/admin/*`

| Method | Path | Auth |
|---|---|---|
| POST | `/perfumes`, `/perfumes/bulk` | `Authorization: Bearer <ADMIN_SECRET>` |
| GET | `/perfumes` | `Authorization: Bearer <ADMIN_SECRET>` |
| DELETE | `/perfumes/:id` | `Authorization: Bearer <ADMIN_SECRET>` |

## Telegram bot setup

1. Create a bot: `@BotFather → /newbot` → save the token.
2. Create a Mini App: `@BotFather → /newapp` → set the URL to `https://<your-domain>`.
3. Open `https://t.me/<bot_username>/app`.

Optional — set a menu button instead of "Send Message":
`/mybots → Bot Settings → Menu Button → Configure Menu Button`

## Documentation

| Need | Document |
|---|---|
| Access, secrets, transition/handover status | [docs/customer-handover.md](docs/customer-handover.md) |
| Architecture (static/dynamic/deployment views, ADRs) | [docs/architecture/README.md](docs/architecture/README.md) |
| Testing strategy and coverage targets | [docs/testing.md](docs/testing.md) |
| Quality requirements and their automated tests | [docs/quality-requirements.md](docs/quality-requirements.md) |
| Sprint history and remaining planned work | [docs/roadmap.md](docs/roadmap.md) |
| Manual acceptance test scenarios | [docs/user-acceptance-tests.md](docs/user-acceptance-tests.md) |
| Team workflow and git process | [docs/development-process.md](docs/development-process.md) |
| Weekly Sprint reports | [reports/](reports/) |

Full documentation is also browsable at the hosted site linked under [Access](#access).