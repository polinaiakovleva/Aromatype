# AGENTS.md — AromaType

Instructions for AI coding agents working in this repository.
See `CLAUDE.md` for full project context, architecture, and implementation history.
See `CONTRIBUTING.md` for the human contributor workflow (branch naming, MR/review
process) — the same rules apply to agent-authored changes.

## Before making changes

1. Read `CLAUDE.md` for project overview and architecture.
2. Check `backend/internal/domain/` first — entities and errors live there
   (`perfume.go`, `cart.go`, `order.go`, `aroma_type.go`, `user.go`, `survey.go`,
   `errors.go`).
3. Understand the clean-architecture dependency direction before adding imports:
   `transport → usecase → domain`; `infrastructure → domain`.
   Never import `transport` or `infrastructure` from `usecase` or `domain`.
4. Two frontends share one backend: `frontend/src/tma/` (Telegram Mini App —
   survey/recommendation flow) and `frontend/src/web/` (web shop — catalogue, cart,
   checkout, orders, profile). Shared components live outside both; check which tree
   a change belongs to before editing.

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
pnpm test        # vitest — run if tests exist for the changed component/page
```

## Environment and secrets

- Never hard-code credentials, IPs, or tokens. All config is in environment variables
  (see `.env.example` for the full list).
- The production server IP (`APP_HOST`) must only appear in `.env`, never in source.
- Do not commit `.env` — only `.env.example`.
- Do not add fallback/default values for secrets in `config.go` — missing required
  secrets should cause visible startup failures, not silent degraded behaviour. The
  payment provider is an intentional exception: missing YooKassa credentials fall back
  to the mock provider with a logged warning, by design (see `docs/customer-handover.md`).

## Docker

- `docker-compose.yml` is for **development only** (DB port exposed, no restart policy).
- `prod-compose.yml` is for **production** (no exposed DB port, restart policies).
- The `frontend/Dockerfile` build context must be the **repo root** (it needs `Caddyfile`).
- The `backend/Dockerfile` build context is `./backend`.

## Database and migrations

- Schema lives in `backend/migrations/`, applied in order by Postgres's
  `docker-entrypoint-initdb.d` — **only on first container start against an empty
  volume**. A new migration file added after the volume already exists requires a
  manual `psql` run or a full volume recreation; there is no migration runner.
- Current migrations: `001_init.sql` (core schema) → `002_orders.sql` →
  `003_order_delivery.sql` → `004_order_items.sql` (line items, replaces the earlier
  one-perfume-per-order model) → `005_aroma_type.sql` → `006_aroma_type_gender.sql`.
- Catalogue data: `perfumes.json` in repo root — seed via the admin bulk-create API
  after first deploy (see `README.md`).
- If the survey or catalogue endpoints return HTTP 500 immediately (sub-millisecond),
  the `perfumes` table is likely empty. Seed it first.

## API conventions

- TMA/public routes under `/api/v1/`; web-shop routes (JWT-authenticated) under
  `/api/web/`. Do not mix the two auth schemes — see `web_middleware.go` vs
  `middleware.go` for how each resolves the caller's Telegram ID.
- JSON in, JSON out. Error shape: `{ "detail": "..." }`.
- Survey and catalogue endpoints are public. Cart/favourites/orders/aroma-type require
  auth (Telegram `X-Telegram-Init-Data` header for TMA, JWT `Authorization: Bearer` for
  web). Admin endpoints require `Authorization: Bearer <ADMIN_SECRET>`.
- Orders are multi-item (`order_items` table, one order per checkout) — do not
  reintroduce a one-perfume-per-order model.

## Payment providers

- `internal/infrastructure/payment/` implements `usecase.PaymentProvider` twice: a
  `mock` provider (default, no external calls, safe for demo/testing) and a real
  `yookassa` provider. Selected via `PAYMENT_PROVIDER` env var.
- Never trust a payment webhook body directly — always re-fetch authoritative status
  from the provider (`GetPayment`) before mutating order state. See
  [ADR-005](docs/architecture/adr/0005-yookassa-payment-provider.md).
- Full activation steps for real payments: `docs/customer-handover.md` §7.

## Caddyfile

- Do not remove the `response_header_timeout 180s` on `/api/*` — the LLM can take
  up to 2 minutes to respond.
- Security headers are set globally at the top of the `:80` block; do not duplicate
  them per-route.

## What to avoid

- Do not mock the database in tests if integration tests exist — use a real DB
  (`backend/integration/`, gated on `TEST_DATABASE_URL`).
- Do not change the `filterCandidates` stem length (5 runes) without testing against
  Russian family names from `perfumes.json`.
- Do not lower or skip any Assignment 4 QRT thresholds (200ms p95 latency, health
  200, 401 on unauthenticated protected routes) — see `docs/quality-requirement-tests.md`.
- Do not leave `internal/transport/http` coverage below 30% — add unit tests
  (fake-repository pattern, see `handlers_unit_test.go`) for new handler code.

## Where to find more

| Need | Document |
|---|---|
| Full project context, architecture, implementation history | `CLAUDE.md` |
| Human contributor workflow | `CONTRIBUTING.md` |
| Access, secrets, transition/handover state | `docs/customer-handover.md` |
| Architecture (static/dynamic/deployment views, ADRs) | `docs/architecture/README.md` |
| Testing strategy and coverage targets | `docs/testing.md` |
