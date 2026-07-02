# AromaType — Architecture Documentation

This document describes the software architecture of AromaType across three views:
static (component structure), dynamic (key request flows), and deployment (runtime topology).

---

## Table of Contents

1. [Static View — Component Diagram](#static-view--component-diagram)
2. [Dynamic View — Sequence Diagrams](#dynamic-view--sequence-diagrams)
3. [Deployment View](#deployment-view)
4. [Architecture Decision Records](#architecture-decision-records)

---

## Static View — Component Diagram

### Diagram

Source: [`static-view/component-diagram.puml`](static-view/component-diagram.puml)

![Component Diagram](static-view/component-diagram.svg)

### What the diagram shows

The diagram presents the main internal components of AromaType and their relationships with external systems.

**Frontend** is a single Vite bundle that serves two applications from the same build artifact. At runtime, `App.tsx` selects which application to render based on the presence of `Telegram.WebApp.initData` and the `tg_init_data` URL parameter:
- **TMA Frontend** — the Telegram Mini App (survey flow, recommendation cards). Communicates with the backend using the `X-Telegram-Init-Data` header for authentication.
- **Web Shop Frontend** — the browser-based shop (catalogue, cart, favourites, product pages). Authenticates via JWT Bearer tokens obtained through the Telegram Login Widget.

**Go Backend** is structured in three explicit layers following a dependency inversion pattern:

| Layer | Responsibility |
|---|---|
| **Transport** (`internal/transport/http`) | HTTP routing (Gin), request binding, middleware (CORS, TMA auth, JWT auth, admin auth), response mapping |
| **Usecase** (`internal/usecase`) | Business logic — perfume search, LLM recommendation, cart, favourites, orders |
| **Infrastructure** (`internal/infrastructure`) | PostgreSQL repositories (pgx/v5), OpenRouter LLM client, Telegram verifiers, JWT service, payment stub |

Dependencies flow strictly inward: Transport → Usecase → Infrastructure. The domain package (`internal/domain`) defines shared types and errors with no outward dependencies.

**External systems:**
- **Telegram Bot API** — hosts the bot entry point (`@aromatype_bot`) that launches the TMA
- **Telegram Login Widget** — used by the Web Shop for browser-based Telegram authentication
- **OpenRouter / GPT-4o-mini** — LLM API called by the backend to generate scent profiles and recommendations
- **PostgreSQL 16** — primary datastore for all persistent state (perfumes, users, cart, favourites, orders)

**Caddy** acts as the single entry point: it serves the frontend static bundle and reverse-proxies `/api/**` requests to the Go backend.

### Coupling and cohesion

The codebase exhibits **low coupling and high cohesion** within each layer:

- The Transport layer knows only about Usecase interfaces (`usecase.AuthVerifier`, `usecase.PerfumeRepository`, etc.), never about concrete infrastructure implementations.
- The Usecase layer depends on repository and provider interfaces defined in `usecase/ports.go`, not on pgx or any external SDK directly.
- The Infrastructure layer implements those interfaces; swapping PostgreSQL for another store or OpenRouter for another LLM provider requires changes only within Infrastructure.

The main coupling risk is the shared frontend bundle: TMA and Web Shop share `src/components/` and `src/api/`, which keeps the bundle size manageable but means a breaking change to a shared component affects both surfaces. This is an acceptable trade-off given the small team size and overlapping feature set.

### Quality requirements supported by this structure

| QR | How the structure supports it |
|---|---|
| **QR-01 Performance (p95 ≤ 200 ms)** | The layered backend avoids cross-layer blocking: Transport does no I/O, Usecase coordinates but does not implement I/O, Infrastructure holds the connection pool. Caddy adds minimal proxy overhead. The absence of an ORM keeps query paths short. |
| **QR-02 Availability (health check ≤ 1 s)** | `GET /api/v1/health` is handled at the Transport layer with a direct pool ping, bypassing Usecase and Infrastructure business logic. Caddy can route around a crashed backend instance in a multi-replica setup. |
| **QR-03 Security (401 on unauthenticated access)** | Authentication is enforced at the Transport layer by dedicated middleware (`TelegramAuth`, `RequireWebAuth`, `AdminAuth`) before any handler or Usecase code runs. The middleware is registered per route group, making it impossible to accidentally expose a protected route without explicit middleware attachment. |

---

## Dynamic View — Sequence Diagrams

### Diagram — Survey & Recommendation Flow

Source: [`dynamic-view/recommend-flow.puml`](dynamic-view/recommend-flow.puml)

![Recommend Flow](dynamic-view/recommend-flow.svg)

> To regenerate the SVG from the PlantUML source: `plantuml -tsvg docs/architecture/dynamic-view/recommend-flow.puml`

### What the diagram shows

The diagram traces the end-to-end flow of a user completing the perfume survey in the Telegram Mini App and receiving AI-generated recommendations. It covers seven distinct phases:

1. **Survey submission** — the user completes all survey steps (gender, accord preferences, occasions, budget) and the TMA posts the answers to `POST /api/v1/survey` with a Telegram initData header.
2. **Authentication** — the Go Backend middleware verifies the HMAC-SHA256 signature of initData before any handler code runs.
3. **Candidate fetch** — the backend queries PostgreSQL for the full perfume catalogue.
4. **Candidate filtering** — `filterCandidates()` narrows the catalogue by gender and accord family; falls back to gender-only filtering if fewer than 15 family matches are found.
5. **LLM call** — the backend sends the survey answers and candidate accords to OpenRouter (`gpt-4o-mini`) and receives a structured scent profile.
6. **Matching** — `Recommend()` scores each candidate by accord overlap with the profile and selects the top-N perfumes with per-perfume reasons.
7. **Display** — the TMA navigates to `/results` and renders recommendation cards.

### Why this scenario matters

This is the core value of AromaType. Every other feature — the catalogue, the cart, the web shop — is peripheral. The survey-to-recommendation flow is what differentiates the product from a generic perfume shop: it uses AI to personalise fragrance selection based on individual taste signals. If this flow is broken or slow, the product has no value proposition.

### Architectural decisions and integration boundaries this diagram helps reason about

**LLM as an external dependency (risk).**
The call to OpenRouter is the only synchronous external HTTP call in the critical user path. If OpenRouter is slow or unavailable, the entire survey response is blocked. This is a latency and availability risk that is currently unmitigated (no fallback provider, no cached profile). The diagram makes this boundary explicit: everything left of the LLM participant is under our control; everything at the LLM participant and beyond is not.

**QR-01 (latency p95 ≤ 200 ms) is NOT covered by this flow.**
The 200 ms threshold applies to catalogue and cart endpoints, not to the survey endpoint — the LLM call alone typically takes 1–3 s. This distinction is intentional and documented in `docs/quality-requirements.md`.

**Authentication enforcement at the transport layer.**
The diagram shows auth verification happening inside the Go Backend before the DB query — this is the middleware pattern described in the static view. The LLM never receives user identity; it only receives survey answers and accord lists, which limits data exposure to the external service.

**PostgreSQL as the single source of truth for perfume data.**
Candidate filtering and final matching both operate on the in-memory slice returned by the DB query. There is no second DB call after the LLM responds — the scored results come from the same slice. This keeps the matching step fast and avoids a race condition between the catalogue state at LLM-call time and match time.

---

## Deployment View

### Diagram

Source: [`deployment-view/deployment-diagram.puml`](deployment-view/deployment-diagram.puml)

![Deployment Diagram](deployment-view/deployment-diagram.svg)

> To regenerate the SVG from the PlantUML source: `plantuml -tsvg docs/architecture/deployment-view/deployment-diagram.puml`

### What the diagram shows

AromaType runs as three Docker containers on a single **University VM** (`10.93.26.174`), connected via an internal Docker bridge network.

| Container | Image / Runtime | Exposed ports | Role |
|---|---|---|---|
| `caddy` | Caddy 2 (custom image) | :80, :443 | TLS termination, static bundle serving, `/api/**` reverse-proxy |
| `server` | Go 1.25 binary (scratch image) | :8080 (internal only) | Gin HTTP API — Transport / Usecase / Infrastructure layers |
| `db` | `postgres:16-alpine` | :5432 (internal only) | Primary datastore |

**External systems** reachable from the `server` container:
- **Telegram Infrastructure** — HMAC verification of TMA `initData` (Mini App verifier) and Login Widget payloads (web verifier). No persistent webhook; verification is done on-request using the bot token.
- **OpenRouter / GPT-4o-mini** — HTTPS REST call made by the LLM usecase during survey processing.

**User paths:**
- Telegram users open the TMA inside Telegram; the Telegram client launches the Mini App URL. The TMA authenticates each request with `X-Telegram-Init-Data`.
- When a TMA user navigates to the web shop, `window.location.href` forwards them to the Caddy origin with `?tg_init_data=…` in the URL. The web shop auto-calls `POST /api/web/auth/tma` to exchange initData for a JWT.
- Browser users who visit the web shop directly authenticate via the Telegram Login Widget → `POST /api/web/auth/telegram` → JWT.

### Deployment decisions

| Decision | Rationale |
|---|---|
| Single VM, single compose stack | Sufficient for the expected load at university-project scale; avoids Kubernetes overhead. |
| Caddy as reverse proxy | Automatic HTTPS (Let's Encrypt), zero-config static file serving, minimal configuration surface. |
| Internal Docker network | `server` and `db` are not exposed to the public internet; only Caddy has public ports. |
| No load balancer | Single-replica deployment; horizontal scaling would require a session-less token approach — already satisfied by stateless JWTs. |

---

## Architecture Decision Records

The four ADRs below correspond directly to structural choices visible in the
views above, and each one is anchored to at least one quality requirement in
[`docs/quality-requirements.md`](../quality-requirements.md):

- **ADR-001** explains the choice of the Go + Gin backend itself — the
  foundation the Transport/Usecase/Infrastructure layering in the Static View
  is built on, and the main lever behind **QR-01** (p95 latency).
- **ADR-002** and **ADR-004** together explain the authentication boundary
  drawn in the Static View (`TelegramAuth` vs. `RequireWebAuth` middleware) and
  exercised in the Dynamic View's auth step — both support **QR-03**
  (unauthenticated requests must return exactly `401`).
- **ADR-003** explains the one external, synchronous dependency called out as a
  risk in the Dynamic View (the OpenRouter LLM call on the survey path), and
  documents why that endpoint is exempt from the **QR-01** latency threshold
  while **QR-02** (health/availability) still covers the backend+DB path
  independently of it.

In short: the Static View shows *what* the layers and boundaries are, the
Dynamic and Deployment Views show *how* they behave at request- and
runtime-level, and the ADRs record *why* those specific boundaries were chosen
over the alternatives the team considered.

| ID | Title | Status |
|---|---|---|
| [ADR-001](adr/0001-go-backend.md) | Go + Gin as the Backend Framework | Accepted |
| [ADR-002](adr/0002-telegram-auth.md) | Telegram-only Authentication for the Web Marketplace | Accepted |
| [ADR-003](adr/0003-llm-provider.md) | OpenRouter as LLM Provider | Accepted |
| [ADR-004](adr/0004-jwt-web-auth.md) | JWT for Web Marketplace Authentication | Accepted |
