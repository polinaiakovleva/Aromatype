# Quality Requirement Tests

Automated evidence for each quality requirement defined in [quality-requirements.md](quality-requirements.md).

---

### QRT-01 — API Response Time (p95 ≤ 200 ms)

- **Linked QR**: [QR-01](quality-requirements.md#qr-01--api-response-time)
- **Type**: Automated integration test
- **File**: [backend/integration/latency_test.go](../backend/integration/latency_test.go)
- **Test functions**: `TestLatency_Health`, `TestLatency_ListPerfumes`, `TestLatency_WebCart_Authenticated`
- **Evidence**: CI run log showing all three tests pass within threshold
- **How to run**: `TEST_DATABASE_URL=<dsn> go test ./integration/... -run TestLatency -v`

---

### QRT-02 — Health Endpoint Returns 200

- **Linked QR**: [QR-02](quality-requirements.md#qr-02--health-endpoint-availability)
- **Type**: Automated integration test
- **File**: [backend/integration/health_test.go](../backend/integration/health_test.go)
- **Test function**: `TestHealth`
- **Evidence**: CI run log — test passes whenever DB is reachable
- **How to run**: `TEST_DATABASE_URL=<dsn> go test ./integration/... -run TestHealth -v`

---

### QRT-03 — Protected Routes Reject Unauthenticated Requests

- **Linked QR**: [QR-03](quality-requirements.md#qr-03--authentication-enforcement)
- **Type**: Automated integration test
- **Files**: [backend/integration/web_cart_test.go](../backend/integration/web_cart_test.go),
            [backend/integration/web_orders_test.go](../backend/integration/web_orders_test.go),
            [backend/integration/web_favorites_test.go](../backend/integration/web_favorites_test.go)
- **Test functions**: `TestWebCart_NoToken`, `TestCreateOrder_NoAuth`, `TestFavorites_NoAuth`
- **Evidence**: All three return exactly HTTP 401 with `{"detail":"Не авторизован"}`
- **How to run**: `TEST_DATABASE_URL=<dsn> go test ./integration/... -run "TestWebCart_NoToken|TestCreateOrder_NoAuth|TestFavorites_NoAuth" -v`
