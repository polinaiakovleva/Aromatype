# Agent Guidance — AromaType

This file gives AI coding agents (Claude Code or similar) the context needed to work
safely and effectively in this repository. It complements
[CONTRIBUTING.md](./CONTRIBUTING.md), which describes the human contribution workflow.

---

## Project summary

AromaType is a fragrance recommendation platform consisting of a Telegram Mini App
(TMA) and a web shop, sharing one Go backend and PostgreSQL database. Core feature:
deterministic aroma-type classification (Amplifier/Transformer/Refiner/Reactor) from
an 8-question survey, with an LLM used only to generate plain-language explanations
— not for classification. See [docs/architecture/README.md](./docs/architecture/README.md)
for the full system design.

---

## Before making changes

1. **Read the relevant architecture view** under `docs/architecture/` if the change
   touches system structure, a major flow, or deployment — don't guess at how
   components connect.
2. **Check for an existing pattern** before introducing a new one. This codebase has
   established conventions for: gender/family fragrance matching
   (`internal/usecase/perfume_families.go`), auth (`AuthContext.tsx` on web,
   `TMA initData` verification on backend), and mode resolution between TMA/shop
   contexts — extend these rather than writing parallel logic.
3. **Check `docs/definition-of-done.md`** for the current completion standard,
   including required test coverage and CI gates.

---

## Critical safety notes for local development

- **Never run the backend locally with a real `TELEGRAM_BOT_TOKEN` in `.env`** unless
  intentionally testing bot behavior. `main.go` starts a real long-polling Telegram
  bot instance whenever a token and `TMA_BASE_URL` are present, which will conflict
  with the production bot's polling and cause silent failures there. Leave the token
  empty for local backend runs.
- **`go run` spawns a child process** that is not killed by `pkill` matching the
  `go run` command pattern — kill by port instead: `lsof -ti:8080 | xargs kill`.
- **Never run destructive Docker commands against the production VM**
  (`10.93.26.174`) without explicit confirmation from the user — `docker compose down`
  without care can remove volumes (including the production database). Prefer
  read-only inspection (`docker ps`, `docker logs`, `git log`) unless a deployment is
  explicitly requested.
- **Do not commit real secrets** — `.env` is gitignored; only `.env.example` with
  placeholder/commented values belongs in the repository.

---

## Testing expectations

- Backend: `go test ./internal/... -v` and `staticcheck ./...` must pass
- Frontend: `pnpm run test`, `pnpm run build`, `pnpm run type-check` must pass
- New quality-relevant logic (e.g. scoring, filtering, matching) should have unit
  tests; new user-facing flows spanning multiple components should have integration
  tests — see [docs/testing.md](./docs/testing.md) for current coverage status per
  module
- Do not rely only on `jsdom`-based tests to verify Telegram WebView-specific
  behavior (e.g. `localStorage` persistence across TMA navigation) — these have
  caused real regressions that unit tests alone did not catch. Flag when a fix needs
  real-device/real-Telegram verification rather than claiming it's resolved from
  tests alone.

---

## When diagnosing bugs

Prefer root-cause diagnosis over symptom patching:

1. Reproduce locally first if possible (real browser via CDP/headless Chrome, not
   only `jsdom`, for anything UI-navigation related)
2. Check `git log` for recent changes to the affected files before assuming the bug
   is new — several past regressions in this project were caused by earlier fixes
   interacting badly, not by unrelated new bugs
3. State clearly what you verified and how (e.g. "confirmed via curl", "reproduced
   in headless Chrome with a real backend call") rather than asserting a fix without
   having reproduced the original failure
4. If you cannot reproduce a reported bug in your environment, say so explicitly and
   explain what you checked, rather than assuming it's fixed

---

## Documentation that must stay current

If your change affects any of the following, update the corresponding file in the
same MR:

| Change type | Update |
|-------------|--------|
| New/changed architecture, major flow, or deployment topology | `docs/architecture/` (relevant view) + ADR if it's a significant decision |
| New/changed critical module or test coverage | `docs/testing.md` |
| New/changed quality requirement or its verification | `docs/quality-requirements.md` + `docs/quality-requirement-tests.md` |
| Change to setup, run, or deployment steps | `README.md`, `docs/customer-handover.md` |
| Change to git/review workflow or configuration handling | `docs/development-process.md` |
| User-visible change | `CHANGELOG.md` under `[Unreleased]` |

---

## What not to do

- Don't disable or relax CI quality gates to make a change pass — fix the underlying
  issue or flag it explicitly for a human decision
- Don't introduce a second LLM client or duplicate matching/filtering logic when an
  existing one can be extended
- Don't assume test-passing means production-correct for anything involving Telegram
  WebView, browser navigation timing, or real external API behavior (LLM, payment
  provider) — these have historically diverged from what unit tests show