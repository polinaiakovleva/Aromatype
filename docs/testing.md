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
| Recommendation / usecase logic | `backend/internal/usecase` | 30% | **53.9%** ✅ |
| Telegram infrastructure | `backend/internal/infrastructure/telegram` | 30% | **31.1%** ✅ |
| HTTP transport layer | `backend/internal/transport/http` | 30% | **53.4%** ✅ |
| Payment providers (mock + YooKassa) | `backend/internal/infrastructure/payment` | 30% | **78.2%** ✅ |
| Aroma type scoring (`aroma_scoring.go`) | `backend/internal/usecase` | 30% | **covered — see aroma_scoring_test.go** ✅ |
| Perfume families matching (`perfume_families.go`) | `backend/internal/usecase` | 30% | **covered — see gender_filter_test.go** ✅ |

`internal/transport/http` was previously below threshold (29.2%, carried over from
Assignment 4) and was closed to 53.4% in Sprint 4 by adding fake-repository-backed unit
tests for cart, favorite, order, and perfume handlers (see `handlers_unit_test.go`) —
see [Sprint 4 milestone](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/4).
`internal/infrastructure/telegram` is closer to its threshold than before (31.1%, down
from 38.6%) after the bot-welcome-flow addition in Sprint 3 introduced untested code —
flagged here as a follow-up, not yet closed.

Global repository coverage is lower — untested modules are primarily infrastructure
glue (config loading, DB migrations, LLM client) where integration tests provide more
meaningful coverage than unit tests.

---

## Unit tests

**Backend unit tests:** `backend/internal/**/*_test.go`

Notable additions this Sprint:
- `aroma_scoring_test.go` — deterministic classification across all 4 aroma types,
  tie-break priority, and the skin-reaction override rule
- `gender_filter_test.go` — gender-based fragrance filtering (male→male+unisex,
  female→female+unisex, unisex not over-broadened, empty gender = unfiltered)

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
- `aroma_type_test.go` / `aroma_type_helpers_test.go` — full survey→scoring→LLM
  explanation→persistence flow, retake/idempotency, GET before/after survey
- `aroma_type_gender_test.go` — gender filter applied end-to-end to recommendations
  and to the uncapped catalogue-matching list
- `latency_test.go` (QRT-01), `health_test.go` (QRT-02), `web_*_test.go` (QRT-03)

Run locally:
```bash
cd backend && TEST_DATABASE_URL=<dsn> go test ./integration/... -v
```

**Pagination:** `TestListPerfumes_Pagination` verifies `GetPage()` returns correct
`LIMIT`/`OFFSET` slices and an accurate `total` across page boundaries (seeded with 45
records to exercise a full page + partial page).

---

## Manual verification (not automated)

Some behaviour is browser/WebView-specific and not practical to cover with automated
tests. These are verified manually as part of PR review instead of counting toward
Definition of Done coverage requirements:

| Behaviour | How verified | Why manual |
|-----------|--------------|------------|
| Catalogue scroll position restored after returning from a product page | Manual check on real device/WebView per the PR checklist | Depends on browser scroll timing and Telegram WebView rendering, not reliably simulated in jsdom |
| No black-frame flash on catalogue remount | Manual check on real Telegram client | Requires observing actual paint timing, not a unit-testable assertion |
| Aroma-type hero flash-free load on the home screen | Manual check across cold/warm cache scenarios | Same category — visual timing, not logic correctness |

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
in the auth, recommendation, and aroma-type services.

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
| `pages` | Hosted documentation site build/deploy | ✅ |

Latest CI pipeline: [Pipeline #49511](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/pipelines/49511)

---

## Gates carried forward from Assignment 4

All coverage thresholds, QRTs, and CI checks established in Assignment 4 remain active
and unchanged in Sprint 3, with the additions listed above (aroma-type scoring, gender
filtering, pagination). No existing gate was relaxed or removed.