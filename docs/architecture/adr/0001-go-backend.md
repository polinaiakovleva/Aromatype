# ADR-001 — Go + Gin as the Backend Framework

**Status:** Accepted  
**Date:** 2026-07-01  
**Deciders:** AromaType development team

---

## Context

At the start of the project the team needed to choose a backend language and web
framework for the AromaType API: a Telegram Mini App backend (survey → LLM-based
perfume recommendations) that would later also serve a browser-based web shop
(catalogue, cart, favourites, orders) from the same service.

Requirements that shaped the decision:

- Low, predictable request latency — the API sits directly in the user-facing
  request path for the Telegram Mini App and (later) the web shop.
- A small team with limited time (university project timeline) — the framework
  needed a shallow learning curve and minimal boilerplate for routing, JSON
  binding, and middleware.
- A single, simple deployment artifact — the target environment is one small VM
  running Docker Compose, with no dedicated platform team to operate a heavier
  runtime.
- Straightforward concurrent I/O — the API talks to PostgreSQL and, for the
  survey flow, to an external LLM API (OpenRouter) concurrently with serving
  other requests.

The team evaluated three options:

| Option | Description |
|---|---|
| **A — Go + Gin** | Compiled, statically typed language with a lightweight HTTP router/middleware framework. |
| **B — Node.js + Express** | JavaScript/TypeScript on the V8 runtime with a minimal web framework. |
| **C — Python + FastAPI** | Python with an async web framework built on Starlette/Pydantic. |

---

## Decision

**Use Go 1.25 with the Gin web framework for the backend.**

Gin provides routing, middleware chaining (used for CORS, Telegram auth, JWT
auth, admin auth), and JSON request/response binding with minimal overhead. The
backend is compiled to a single static binary and shipped in a `scratch` Docker
image (see the Deployment View in `docs/architecture/README.md`), with no
language runtime required in the container.

The layered structure (`transport/http` → `usecase` → `domain`, with
`infrastructure` implementing usecase-defined interfaces) is independent of this
choice, but Go's static typing and explicit interfaces made that dependency
inversion straightforward to enforce at compile time.

---

## Consequences

### Positive

- **Predictable low latency** — Go's goroutine-based concurrency and lack of a
  stop-the-world GC comparable to older JVM/CLR designs keep tail latency low
  under concurrent load, directly supporting **QR-01** (API response time,
  p95 ≤ 200 ms — see [QRT-01](../../../docs/quality-requirement-tests.md#qrt-01--api-response-time-p95--200-ms)).
- **Static typing catches errors at compile time** — request/response structs,
  repository interfaces, and domain types are checked by the compiler, reducing
  a class of runtime errors that would otherwise surface as unhandled 500s in
  production (supports **QR-02**, health/availability, by reducing crash risk).
- **Single self-contained binary** — no interpreter or package manager needed at
  runtime, which keeps the `server` container image small and startup fast; this
  matches the single-VM Docker Compose deployment described in the Deployment
  View.
- **Gin is intentionally minimal** — it does not impose an ORM, a dependency
  injection framework, or a specific project layout, which let the team keep the
  `transport → usecase → domain` layering explicit and enforce "no ORM, pgx/v5
  only" as a project rule without fighting the framework.

### Negative / Trade-offs

- **Smaller ecosystem than Node.js or Python** — some integrations (e.g.
  payment provider SDKs) have less mature Go client libraries, requiring more
  code to be written by hand rather than pulled from a package.
- **More verbose than Python/FastAPI** — explicit error handling
  (`if err != nil`) and manual struct definitions for every request/response
  shape add boilerplate compared to Pydantic models or dynamically typed
  Express handlers.
- **Team unfamiliarity at project start** — none of the team had prior
  production experience with Go, so the first sprint included ramp-up time that
  a Python or Node.js choice would not have required.

---

## Alternatives Considered

**Option B — Node.js + Express**
Rejected: single-threaded event loop makes CPU-bound work (e.g. any future
in-process scoring/matching logic) harder to reason about without extra
worker-thread complexity. JavaScript's lack of static typing (without adding
TypeScript build tooling) increases the risk of runtime errors reaching
production, which works against QR-02.

**Option C — Python + FastAPI**
Rejected: async Python has a smaller performance ceiling under concurrent load
than Go for a mostly I/O-bound API, and packaging a Python service into a
minimal, dependency-free container image is harder than compiling a single Go
binary. FastAPI's async/sync mixing pitfalls (blocking calls inside async
handlers) were judged a higher operational risk for a small team than Go's more
explicit concurrency model.

---

## Related

- [QR-01 — API Response Time](../../../docs/quality-requirements.md#qr-01--api-response-time)
- [QRT-01 — API Response Time (p95 ≤ 200 ms)](../../../docs/quality-requirement-tests.md#qrt-01--api-response-time-p95--200-ms)
- `backend/internal/transport/http/router.go` — Gin router and route registration
- `backend/cmd/api/main.go` — service wiring and startup
