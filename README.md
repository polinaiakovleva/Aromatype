# AromaType

Telegram Mini App for personalised fragrance recommendations.
The user fills a 5-question survey; an LLM picks 3 perfumes from the catalogue and
explains why each one fits — in Russian, in plain language.

Includes a web shop with cart and favourites.

## Documentation

Full project documentation is hosted at [aromatype-86047c.pages.pg.innopolis.university](https://aromatype-86047c.pages.pg.innopolis.university)

## Stack

| Layer | Technology |
|---|---|
| Frontend | React 18, TypeScript, Vite 5 |
| Backend | Go 1.25, Gin |
| Database | PostgreSQL 16 |
| LLM | OpenRouter → GPT-4o-mini |
| Reverse proxy | Caddy 2 |
| Containers | Docker, Docker Compose |

## Project structure

```
AromaType/
├── backend/
│   ├── Dockerfile
│   ├── cmd/api/main.go
│   ├── migrations/001_init.sql
│   └── internal/
│       ├── config/
│       ├── domain/              # entities, errors, validation
│       ├── infrastructure/      # postgres, llm, telegram
│       ├── transport/http/      # gin handlers, router, DTOs
│       └── usecase/             # business logic
├── frontend/
│   ├── Dockerfile
│   └── src/
│       ├── api/                 # fetch client, survey call
│       ├── components/          # Loader, PerfumeCard, ProgressBar, SurveyCard
│       ├── constants/           # survey questions
│       ├── hooks/               # useTelegram
│       ├── pages/               # Welcome, Survey, Loading, Results
│       └── types/
├── Caddyfile
├── docker-compose.yml           # development
├── prod-compose.yml             # production
├── perfumes.json                # catalogue seed data (154 perfumes)
├── .env.example
├── CLAUDE.md                    # AI assistant context
└── AGENTS.md                    # AI agent instructions
```

## Environment variables

Copy `.env.example` to `.env` and fill in all values before starting.

| Variable | Description | Example |
|---|---|---|
| `LLM_API_KEY` | OpenRouter API key | `sk-or-...` |
| `LLM_BASE_URL` | OpenRouter base URL | `https://openrouter.ai/api/v1` |
| `LLM_MODEL` | Model identifier | `openai/gpt-4o-mini` |
| `TELEGRAM_BOT_TOKEN` | Token from @BotFather | `123456:ABC...` |
| `ADMIN_SECRET` | Bearer token for admin endpoints | `openssl rand -hex 32` |
| `DB_PASSWORD` | Postgres password | `openssl rand -hex 16` |
| `DB_USER` | Postgres user | `aromatype` |
| `DB_NAME` | Postgres database name | `aromatype` |
| `APP_HOST` | Server IP or domain (production) | `10.93.26.174` |
| `APP_PORT` | Public HTTP port (production) | `80` |

## Local development

**Prerequisites:** Docker, Docker Compose, Go 1.25, Node 20, pnpm.

```bash
# 1. Clone and configure
git clone <repo-url>
cd AromaType
cp .env.example .env
# edit .env and fill in real values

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
# export vars or source .env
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

The production compose file disables DB port exposure, adds restart policies,
and mounts Caddy certificate volumes.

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

Subsequent deploys (no volume wipe needed):

```bash
git pull
docker compose -f prod-compose.yml up --build -d
```

To wipe everything and start fresh (⚠️ deletes all data):

```bash
docker compose -f prod-compose.yml down -v
# then repeat first deploy steps
```

## App flow

```
/ (Welcome) → /survey (5 steps) → /loading → /results
```

Survey steps: gender → occasion → season → mood → scent families (multi-select).

## API reference

All routes are under `/api/v1/`. Errors return `{ "detail": "..." }`.

### Public

| Method | Path | Description |
|---|---|---|
| GET | `/api/v1/health` | Health check |
| GET | `/api/v1/perfumes` | List all perfumes |
| GET | `/api/v1/perfumes/:id` | Get single perfume |
| POST | `/api/v1/survey` | Submit survey → get recommendations |

**POST /api/v1/survey** request body:

```json
{
  "gender": "Женский",
  "occasion": "Повседневное использование",
  "season": "Весна",
  "mood": "Романтичный",
  "intensity": "Лёгкий",
  "families": ["Цветочные", "Фруктовые"]
}
```

Response:

```json
{
  "profile": "Краткое описание профиля",
  "recommendations": [
    {
      "perfume": { "id": 12, "name": "...", "brand": "...", ... },
      "reason": "Почему этот аромат подходит"
    }
  ]
}
```

### Authenticated (requires `X-Telegram-Init-Data` header)

| Method | Path | Description |
|---|---|---|
| GET | `/api/v1/cart` | Get cart |
| POST | `/api/v1/cart` | Add item |
| POST | `/api/v1/cart/:id/increment` | Increment quantity |
| POST | `/api/v1/cart/:id/decrement` | Decrement quantity |
| DELETE | `/api/v1/cart/:id` | Remove item |
| GET | `/api/v1/favorites` | Get favourites |
| POST | `/api/v1/favorites` | Add to favourites |
| DELETE | `/api/v1/favorites/:id` | Remove from favourites |

### Admin (requires `Authorization: Bearer <ADMIN_SECRET>`)

| Method | Path | Description |
|---|---|---|
| POST | `/admin/perfumes` | Create single perfume |
| POST | `/admin/perfumes/bulk` | Bulk-create perfumes from JSON array |
| GET | `/admin/perfumes` | List all perfumes |
| DELETE | `/admin/perfumes/:id` | Delete perfume |

## Telegram bot setup

1. Create a bot: `@BotFather → /newbot` → save the token.
2. Create a Mini App: `@BotFather → /newapp` → set the URL to `https://<your-domain>`.
3. Open `https://t.me/<bot_username>/app`.

Optional — set a menu button instead of "Send Message":
`/mybots → Bot Settings → Menu Button → Configure Menu Button`
