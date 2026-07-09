# Contributing to AromaType

This is the entry point for anyone making changes to this repository — team members,
new contributors, or AI coding agents. It routes you to the detailed process
documents rather than duplicating them; keep it current if setup, workflow, or
verification steps change.

## Getting set up

See [`README.md`](README.md) for prerequisites, environment variables, and local
run instructions (`docker compose up --build -d`).

## Before you start a change

1. Every change starts from a GitLab issue. If one doesn't exist for what you're
   about to do, create it first.
2. Branch off `main`, named `<issue-number>-short-description` (e.g.
   `41-deployment-diagram`) — see [`docs/development-process.md`](docs/development-process.md#branch-naming)
   for the full convention.
3. Read [`AGENTS.md`](AGENTS.md) before touching backend or frontend code — it
   documents the architecture layering, migration/database gotchas, payment-provider
   conventions, and things not to do (e.g. don't add fallback values for secrets,
   don't reintroduce a one-perfume-per-order model).

## Making the change

- Backend: Go 1.25, Gin, pgx v5. Follow the existing clean-architecture layering
  (`transport → usecase → domain`, `infrastructure → domain`) — see
  [`docs/architecture/README.md`](docs/architecture/README.md).
- Frontend: React 18 + TypeScript + Vite. Two independent trees share one backend —
  `frontend/src/tma/` (Telegram Mini App) and `frontend/src/web/` (web shop).
- Before opening a Merge Request, verify locally:

  ```bash
  # Backend
  cd backend && go build ./... && go vet ./... && go test ./...

  # Frontend
  cd frontend && pnpm type-check && pnpm build && pnpm test
  ```

## Opening a Merge Request

1. Target `main`. Include `Closes #N` in the MR description to link and auto-close
   the issue on merge.
2. Get review from a team member other than the author.
3. All CI checks must pass: `build`, `unit-tests`, `frontend-tests`, `go-tests`,
   `go-staticcheck`, and (on `main`) `lychee-check`.
4. Merge via merge commit (not squash/rebase) — preserves branch history.

Full detail, including the actual Sprint git-history diagram: [`docs/development-process.md`](docs/development-process.md).

## Quality gates you must not weaken

- Don't lower or skip the automated Quality Requirement Tests (200ms p95 latency,
  health-check availability, 401 on unauthenticated protected routes) — see
  [`docs/quality-requirement-tests.md`](docs/quality-requirement-tests.md).
- Don't let `internal/transport/http` coverage drop below 30% — see
  [`docs/testing.md`](docs/testing.md) for the full coverage table and how to add
  handler tests without a database (fake-repository pattern).
- Don't commit `.env`, secrets, or real credentials — see
  [`docs/customer-handover.md`](docs/customer-handover.md) for what configuration
  values exist and how they're handled.

## Releases

Tagged with SemVer (`vX.Y.Z`) on `main`, mapped to a Sprint milestone. `CHANGELOG.md`
is updated by moving `[Unreleased]` entries into a dated section at release time.
