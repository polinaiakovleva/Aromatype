# Testing

## Strategy

Two layers:

- **Unit / smoke tests** — `backend/internal/transport/http/` — no database required. Test handler logic and middleware in isolation using `httptest.NewRecorder`. Fast, always run in CI.
- **Integration tests** — `backend/integration/` — require a real PostgreSQL database. Wire all real handlers (same as `main.go`) via `httptest.NewServer`, run migrations, and hit live HTTP endpoints. Never mock the database.

## How to run locally

```sh
# Unit tests (no DB required)
cd backend && go test ./internal/... -v

# Integration tests (requires TEST_DATABASE_URL)
cd backend
TEST_DATABASE_URL=postgres://user:pass@localhost:5432/aromatype_test \
  go test ./integration/... -v -timeout 120s
```

If `TEST_DATABASE_URL` is not set, integration tests exit cleanly with a skip message rather than failing.

## Coverage targets

| Module | Target |
|---|---|
| `internal/transport/http` | ≥ 30% |
| `internal/infrastructure/auth` | ≥ 30% |
| `internal/infrastructure/telegram` | ≥ 30% |
| `internal/usecase` | ≥ 30% |

Run coverage report:

```sh
cd backend && go test ./internal/... -coverprofile=coverage.out && go tool cover -func=coverage.out
```

## Quality Requirement Tests

The integration suite includes automated QRTs that enforce the measurable thresholds from the quality requirements document:

| QRT | Test(s) | Threshold |
|---|---|---|
| [QRT-01](quality-requirement-tests.md#qrt-01--api-response-time-p95--200-ms) | `TestLatency_*` | p95 ≤ 200 ms |
| [QRT-02](quality-requirement-tests.md#qrt-02--health-endpoint-returns-200) | `TestHealth` | HTTP 200 on every call |
| [QRT-03](quality-requirement-tests.md#qrt-03--protected-routes-reject-unauthenticated-requests) | `TestWebCart_NoToken`, `TestCreateOrder_NoAuth`, `TestFavorites_NoAuth` | HTTP 401 with `{"detail":"Не авторизован"}` |

Do not comment out, skip, or lower thresholds to make QRTs pass — fix the underlying issue instead.
