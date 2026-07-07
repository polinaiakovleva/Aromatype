# Quality Requirements

Three measurable quality requirements for AromaType, following ISO/IEC 25010.

---

### QR-01 — API Response Time

- **ID**: QR-01
- **Sub-characteristic**: Performance efficiency / Time behaviour
- **Scenario**: A single HTTP request to any public or authenticated endpoint under no-load conditions must complete in ≤ 200 ms p95 as measured by the integration test suite running against a local test database.
- **Threshold**: p95 ≤ 200 ms
- **Rationale**: Telegram Mini App users abandon interactions that feel slow; 200 ms is the threshold below which latency is imperceptible.
- **Linked QRT**: [QRT-01](quality-requirement-tests.md#qrt-01--api-response-time-p95--200-ms)
- **Related ADR**: [ADR-001 — Go + Gin as the Backend Framework](architecture/adr/0001-go-backend.md) — documents why the backend stack was chosen to keep latency low; [ADR-003 — OpenRouter as LLM Provider](architecture/adr/0003-llm-provider.md) — documents why the survey endpoint is excluded from this threshold

---

### QR-02 — Health Endpoint Availability

- **ID**: QR-02
- **Sub-characteristic**: Reliability / Availability
- **Scenario**: `GET /api/v1/health` must return HTTP 200 within 1 s whenever the database connection pool has at least one available connection. CI must assert this after every build.
- **Threshold**: HTTP 200 within 1 s
- **Rationale**: Caddy uses the health endpoint for routing; a broken health check takes down the entire site silently.
- **Linked QRT**: [QRT-02](quality-requirement-tests.md#qrt-02--health-endpoint-returns-200)
- **Related ADR**: [ADR-003 — OpenRouter as LLM Provider](architecture/adr/0003-llm-provider.md) — LLM provider availability is a separate risk; health check covers the backend+DB path only

---

### QR-03 — Authentication Enforcement

- **ID**: QR-03
- **Sub-characteristic**: Security / Confidentiality
- **Scenario**: Any request to a protected web route (`/api/web/cart`, `/api/web/orders`, `/api/web/favorites`) without a valid JWT must receive exactly HTTP 401 with body `{"detail":"Не авторизован"}` — no resource data in the response.
- **Threshold**: HTTP 401 with exact error body on every unauthenticated request
- **Rationale**: Cart and order data is personal; unauthenticated reads are a privacy violation regardless of whether data exists for that user.
- **Linked QRT**: [QRT-03](quality-requirement-tests.md#qrt-03--protected-routes-reject-unauthenticated-requests)
- **Related ADR**: [ADR-002 — Telegram-only Authentication](architecture/adr/0002-telegram-auth.md), [ADR-004 — JWT for Web Marketplace Authentication](architecture/adr/0004-jwt-web-auth.md), [ADR-005 — YooKassa as Payment Provider](architecture/adr/0005-yookassa-payment-provider.md) — together these cover both authentication paths (Telegram-native and browser/JWT) that this requirement must hold for, plus webhook verification via re-fetch instead of trusting the notification body

---

## ADR Traceability Summary

| ADR | Title | Addresses |
|---|---|---|
| [ADR-001](architecture/adr/0001-go-backend.md) | Go + Gin as the Backend Framework | QR-01 |
| [ADR-002](architecture/adr/0002-telegram-auth.md) | Telegram-only Authentication | QR-03 |
| [ADR-003](architecture/adr/0003-llm-provider.md) | OpenRouter as LLM Provider | QR-01, QR-02 |
| [ADR-004](architecture/adr/0004-jwt-web-auth.md) | JWT for Web Marketplace Authentication | QR-03 |
| [ADR-005](architecture/adr/0005-yookassa-payment-provider.md) | YooKassa as Payment Provider | QR-03 |

Every quality requirement above links to at least one ADR, and every ADR that
constrains a measurable quality attribute is reflected here. See
[docs/architecture/README.md](architecture/README.md) for the full architecture
index and how these decisions fit into the overall system design.
