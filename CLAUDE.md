# AromaType — CLAUDE.md

Project context for Claude Code and AI coding assistants.

## What this is

AromaType is a Telegram Mini App (TMA) for personalised fragrance recommendations.
The user fills a 5-question survey; the app sends answers to a Go backend that
pre-filters a perfume catalogue and calls an LLM (OpenRouter / GPT-4o-mini) to
return 3 recommendations with plain-language reasons in Russian.

There is also a web shop with cart and favourites functionality.

## Tech stack

| Layer | Technology |
|---|---|
| Frontend | React 18, TypeScript, Vite 5, react-router-dom v6 |
| Package manager | pnpm |
| Backend | Go 1.25, Gin, pgx v5 |
| Database | PostgreSQL 16 |
| LLM | OpenRouter API (model: `openai/gpt-4o-mini`) |
| Reverse proxy | Caddy 2 |
| Container | Docker + Docker Compose |
| Auth | Telegram `initData` HMAC (X-Telegram-Init-Data header); Bearer token for admin |

## Repository layout

```
AromaType/
├── backend/
│   ├── Dockerfile
│   ├── cmd/api/main.go          # entry point
│   ├── go.mod / go.sum
│   ├── migrations/
│   │   └── 001_init.sql         # schema only — no seed data
│   └── internal/
│       ├── config/              # env-based config
│       ├── domain/              # entities + errors + survey validation
│       ├── infrastructure/
│       │   ├── llm/             # OpenRouter HTTP client
│       │   ├── postgres/        # pgx repositories
│       │   └── telegram/        # initData HMAC verifier
│       ├── transport/http/      # Gin handlers, router, middleware, DTOs
│       └── usecase/             # business logic (recommendation, catalog, cart, favourites)
├── frontend/
│   ├── Dockerfile               # build context is repo root (needs Caddyfile)
│   ├── src/
│   │   ├── api/                 # fetch client + survey call
│   │   ├── components/          # Loader, PerfumeCard, ProgressBar, SurveyCard
│   │   ├── constants/survey.ts  # STEPS[], survey questions
│   │   ├── hooks/useTelegram.ts # Telegram WebApp hooks
│   │   ├── pages/               # Welcome, Survey, Loading, Results
│   │   └── types/               # API response types
│   └── vite.config.ts
├── Caddyfile                    # reverse proxy config (security headers + timeouts)
├── docker-compose.yml           # development only
├── prod-compose.yml             # production
├── perfumes.json                # catalogue seed data (154 perfumes)
├── .env.example
└── .lycherc.toml                # lychee link-checker config
```

## Common commands

### Backend

```bash
cd backend
go build ./...            # compile check
go vet ./...              # lint
go test ./...             # run tests
go run ./cmd/api          # run locally (needs .env exported or real env vars)
```

### Frontend

```bash
cd frontend
pnpm install
pnpm dev                  # http://localhost:5173
pnpm build                # production build → dist/
pnpm type-check           # tsc --noEmit
```

### Docker (development)

```bash
# from repo root
docker compose up --build -d
docker compose logs -f server
docker compose down
docker compose down -v    # also wipes postgres_data volume
```

### Docker (production)

```bash
docker compose -f prod-compose.yml up --build -d
docker compose -f prod-compose.yml logs -f
```

## Seeding the database

The migration creates the schema but inserts no data.
After first `docker compose up`, load the catalogue:

```bash
curl -X POST http://localhost/admin/perfumes/bulk \
  -H "Authorization: Bearer $ADMIN_SECRET" \
  -H "Content-Type: application/json" \
  -d @perfumes.json
```

The database is not re-seeded on restart unless the `postgres_data` volume is
wiped (`docker compose down -v`). If you wipe it, re-run the curl above.

## Architecture notes

**Clean architecture layers** (dependency direction: inward):

```
transport/http  →  usecase  →  domain
                ↓
          infrastructure
```

- `domain/` has no external imports — only stdlib errors.
- `usecase/` depends on interfaces (`ports.go`), not concrete repos.
- `infrastructure/` implements those interfaces (postgres, llm, telegram).
- `transport/http/` maps HTTP ↔ domain via DTOs and calls usecases.

**LLM pipeline**

1. `RecommendationService.Recommend` calls `filterCandidates` to narrow the full
   catalogue by gender, then by scent family (5-rune Russian stem match).
2. If fewer than 15 candidates remain after family filter, it falls back to
   gender-only. The fallback exists because Russian morphology makes exact-string
   family matching unreliable.
3. The filtered list + survey are serialised into a user message and sent to the
   LLM with a strict JSON schema prompt.
4. The LLM returns `{ profile, recommendations: [{id, reason}] }`.
5. IDs are looked up in the candidate map to reconstruct full `Perfume` objects.

**Timeouts**

| Layer | Timeout |
|---|---|
| Go HTTP server `WriteTimeout` | 130 s |
| LLM `http.Client.Timeout` | 120 s |
| Caddy `/api/*` `response_header_timeout` | 180 s |
| Caddy `/admin/*` `response_header_timeout` | 30 s |

**Auth**

- `/api/v1/survey`, `/api/v1/perfumes*` — no auth required.
- `/api/v1/cart/*`, `/api/v1/favorites/*` — require `X-Telegram-Init-Data` header (HMAC verified).
- `/admin/*` — require `Authorization: Bearer <ADMIN_SECRET>`.

## Environment variables

All config comes from environment. See `.env.example` for the full list.
`config.go` also accepts `DATABASE_URL` directly (overrides individual DB_* vars).

## Known issues / TODO

- Family/accord matching uses a 5-rune Russian stem. This works for most families
  but can miss edge cases with very short words.
- No database migrations runner — schema is applied by Docker's
  `docker-entrypoint-initdb.d` on first container start. If you change the schema,
  drop and recreate the volume.
- `perfumes.json` is the single source of truth for catalogue data. Keep it in sync
  with whatever is seeded in production.
