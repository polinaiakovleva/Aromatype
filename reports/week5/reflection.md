# Individual Reflection — Sprint 2 (Week 5)

## What went well

The integration test suite gave us immediate confidence that the new `/api/web/*` routes
work correctly with a real database. Previously we relied on manual Postman tests; now CI
catches regressions automatically on every MR.

Writing ADR-003 and ADR-004 forced us to articulate trade-offs we had made implicitly —
particularly the decision to use OpenRouter without a fallback provider. Documenting the
risk (LLM outage blocks survey completion) is more useful than pretending the risk doesn't
exist.

## What was difficult

Wiring the integration test `main_test.go` to reuse the same handler wiring as `main.go`
without duplicating code was non-trivial. The solution — extracting handler construction
into a shared function — improved the production code's testability as a side effect.

The latency QRT (200 ms p95) was initially failing on the CI runner because GitHub Actions
free-tier runners are slower than local machines. The fix was to ensure the test database
has the migrations applied before the latency run and to use sequential (not parallel)
requests in the p95 measurement to avoid goroutine scheduling noise.

## What I would do differently

Start integration tests in Sprint 1, not Sprint 2. The web auth and cart endpoints existed
for three weeks before they had integration test coverage. We discovered two edge-case bugs
(null scan on `provider` column, zero `telegram_id` in JWT) only when writing the tests.

## Lessons for Sprint 3

- Test-first (or test-alongside) for all new endpoints
- Add ADR creation to the Definition of Done for any architectural decision
- Update `docs/testing.md` coverage targets if new modules are added
