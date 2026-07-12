# Contributing to AromaType

This document describes how to contribute code, documentation, or fixes to this
repository. It reflects the team's actual workflow — see
[docs/development-process.md](./docs/development-process.md) for the full detailed
process, git conventions, and configuration management approach.

---

## Quick start

1. **Find or create an issue** describing the change. Every change should be
   traceable to an issue.
2. **Create a branch** named `<issue-number>-short-description`
   (e.g. `62-fix-checkout-validation`).
3. **Make your change**, following the setup steps below to run the project locally.
4. **Open a Merge Request** targeting `main`, with `Closes #<issue-number>` in the
   description.
5. **Get it reviewed** by at least one other team member.
6. **Merge** once CI is green and the review is approved.

---

## Local setup

### Prerequisites

- Go 1.25+
- Node.js 20+ with `pnpm`
- Docker and Docker Compose (for running PostgreSQL and the full stack locally)

### Running the backend

```bash
cd backend
cp .env.example .env   # fill in required values — see .env.example comments
go run ./cmd/api
```

**Important:** if `.env` contains a real `TELEGRAM_BOT_TOKEN`, running the backend
locally will start a real Telegram bot long-polling instance, which will conflict
with the production bot. For local development, leave `TELEGRAM_BOT_TOKEN` empty
unless you specifically need to test bot behaviour, and remember to fully stop the
process afterward (`lsof -ti:8080 | xargs kill`, not `pkill` by command pattern —
`go run` spawns a child process that outlives a pattern-matched kill).

### Running the frontend

```bash
cd frontend
pnpm install
pnpm run dev
```

### Running the full stack (backend + frontend + database)

```bash
docker compose up -d --build
```

---

## Verification before opening a Merge Request

Run these locally and make sure they pass — CI will run the same checks:

```bash
# Backend
cd backend
go build ./...
go test ./internal/... -v
staticcheck ./...

# Frontend
cd frontend
pnpm run build
pnpm run test
pnpm run type-check
```

If your change touches architecture, a major data/control flow, or the deployment
topology, also update the relevant view under `docs/architecture/` or add an ADR
under `docs/architecture/adr/` — see
[docs/definition-of-done.md](./docs/definition-of-done.md) for when this applies.

---

## Merge Request expectations

- Use the extended MR template (auto-populated when you open an MR)
- List each acceptance criterion from the linked issue and how you verified it
- Update `CHANGELOG.md` under `[Unreleased]` for any user-visible change
- Keep the branch focused — one issue's scope per MR where practical

---

## Code review expectations

- A reviewer must be someone other than the author
- Review for: correctness against acceptance criteria, test coverage of new logic,
  consistency with existing patterns in the codebase, and whether documentation
  needs updating alongside the code
- Approve only once CI is green

---

## Style and conventions

- **Backend (Go):** follow standard Go formatting (`gofmt`), package structure follows
  `transport → usecase → infrastructure` layering — see
  [docs/architecture/README.md](./docs/architecture/README.md) for the static view
- **Frontend (TypeScript/React):** functional components with hooks, Tailwind for
  styling, existing design tokens (`--accent`, `--bg`, `--accent-light`, etc.) rather
  than new ad-hoc colours
- **Commit messages:** short imperative summary (`fix: ...`, `feat: ...`,
  `docs: ...`), consistent with the existing commit history

---

## Questions?

See [docs/customer-handover.md](./docs/customer-handover.md) for current project
status and contacts, or open an issue with the `question` label.