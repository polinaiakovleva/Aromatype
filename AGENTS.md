# AGENTS.md — AromaType

Instructions for AI coding agents working in this repository.
See `CLAUDE.md` for full project context, architecture, and commands.

## Before making changes

1. Read `CLAUDE.md` for project overview and architecture.
2. Check `backend/internal/domain/` first — entities and errors live there.
3. Understand the clean-architecture dependency direction before adding imports:
   `transport → usecase → domain`; `infrastructure → domain`.
   Never import `transport` or `infrastructure` from `usecase` or `domain`.

## What to run to verify backend changes

```bash
cd backend
go build ./...   # must pass before committing
go vet ./...     # must pass
go test ./...    # run if tests exist for the changed package
```

## What to run to verify frontend changes

```bash
cd frontend
pnpm type-check  # tsc --noEmit — must pass
pnpm build       # must succeed
```

## Environment and secrets

- Never hard-code credentials, IPs, or tokens. All config is in environment variables.
- The actual IP `10.93.26.174` must only appear in `.env` (`APP_HOST`), never in source.
- Do not commit `.env` — only `.env.example`.

## Docker

- `docker-compose.yml` is for **development only** (DB port exposed, no restart).
- `prod-compose.yml` is for **production** (no exposed DB, restart policies, volumes).
- The `frontend/Dockerfile` build context must be the **repo root** (it needs `Caddyfile`).
- The `backend/Dockerfile` build context is `./backend`.

## Database

- Schema: `backend/migrations/001_init.sql` (tables only, no data).
- Data: `perfumes.json` in repo root — seed via admin API after first deploy.
- No migration runner: schema is applied by Postgres `docker-entrypoint-initdb.d` on
  first container start. Schema changes require volume recreation.
- If the survey endpoint returns HTTP 500 immediately (sub-millisecond), the
  perfumes table is likely empty. Seed it first.

## API conventions

- All routes under `/api/v1/`.
- JSON in, JSON out. Error shape: `{ "detail": "..." }`.
- Survey and catalogue endpoints are public. Cart/favourites require Telegram auth.
- Admin endpoints require `Authorization: Bearer <ADMIN_SECRET>`.

## Caddyfile

- Do not remove the `response_header_timeout 180s` on `/api/*` — the LLM can take
  up to 2 minutes to respond.
- Security headers are set globally at the top of the `:80` block; do not duplicate
  them per-route.

## What to avoid

- Do not add fallback values for secrets in `config.go` — missing secrets should
  cause visible failures, not silent degraded behaviour.
- Do not mock the database in tests if integration tests exist — use a real DB.
- Do not change the `filterCandidates` stem length (5 runes) without testing against
  Russian family names from `perfumes.json`.
