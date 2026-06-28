# Testing Strategy — AromaType

This document describes the team's automated testing strategy, critical modules,
coverage targets, and links to test locations. All tests listed here are maintained
project assets and must remain passing as the product evolves.

---

## Stack and test tooling

| Component | Language | Test framework | Coverage tool |
|-----------|----------|---------------|--------------|
| Backend | Go | `testing` (stdlib) + `httptest` | `go test -cover` |
| Frontend | TypeScript / React | Vitest + @testing-library/react | `@vitest/coverage-v8` |

---

## Critical modules and coverage targets

| Module | Location | Minimum coverage | Current coverage |
|--------|----------|-----------------|-----------------|
| Auth service (Telegram hash verification) | `backend/internal/infrastructure/auth` | 30% | **85.0%** ✅ |
| Recommendation / usecase logic | `backend/internal/usecase` | 30% | **61.1%** ✅ |
| Telegram infrastructure | `backend/internal/infrastructure/telegram` | 30% | **38.6%** ✅ |
| HTTP transport layer | `backend/internal/transport/http` | 30% | **29.2%** ⚠️ |

> `internal/transport/http` is marginally below the 30% threshold at 29.2%. Additional
> handler tests are planned for Sprint 3 to bring this module above the threshold.

Global repository coverage is lower — untested modules are primarily infrastructure
glue (config loading, DB migrations, LLM client) where integration tests provide more
meaningful coverage than unit tests.

---

## Unit tests

**Backend unit tests:** `backend/internal/**/*_test.go`

Run locally:
```bash
cd backend && go test ./internal/... -cover
```

**Frontend unit tests:** `frontend/src/**/*.test.tsx`

Run locally:
```bash
cd frontend && pnpm run test
```

---

## Integration tests

**Backend integration tests:** `backend/integration/*_test.go`
- `main_test.go` — end-to-end API tests including auth, cart, and recommendation flows

Run locally:
```bash
cd backend && TEST_DATABASE_URL=<dsn> go test ./integration/... -v
```

---

## Quality Requirement Tests

Automated QRTs run as part of the `go-tests` CI job. See
`docs/quality-requirement-tests.md` for full QRT definitions and evidence.

| QRT | Test location | Status |
|-----|--------------|--------|
| QRT-01: API latency p95 ≤ 200ms | `backend/integration/latency_test.go` | ✅ Passing in CI |
| QRT-02: Health endpoint returns 200 | `backend/integration/health_test.go` | ✅ Passing in CI |
| QRT-03: Protected routes reject unauthenticated requests | `backend/integration/web_*_test.go` | ✅ Passing in CI |

---

## Additional QA check — staticcheck

**Tool:** `staticcheck` (honnef.co/go/tools)
**CI job:** `go-staticcheck`
**Status:** ✅ Passing

Staticcheck catches unused code, incorrect API usage, and deprecated functions.
Particularly useful for catching mistakes in JSON unmarshalling and error handling
in the auth and recommendation services.

---

## CI integration

All tests run automatically in `.gitlab-ci.yml` on every push to `main`.

| CI job | What it runs | Status |
|--------|-------------|--------|
| `build` | Frontend build | ✅ |
| `unit-tests` | Frontend Vitest tests | ✅ |
| `frontend-tests` | Frontend Vitest + coverage | ✅ |
| `go-tests` | Backend Go tests + coverage | ✅ |
| `go-staticcheck` | Go static analysis | ✅ |
| `lychee-check` | Markdown link checking | ✅ |

Latest CI pipeline: https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/pipelines/48135