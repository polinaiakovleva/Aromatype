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
- **CatalogCacheContext** — a ref-based context (not React state, so updates don't re-render) mounted above the router in `web/App.tsx`. It holds the last-loaded perfume list, pagination offset, total count, and scroll position so React Router's full unmount/remount of `Catalog.tsx` on navigation doesn't reset the list to page one or lose scroll position. Added to fix a black-screen/scroll-reset/pagination-restart bug on back-navigation from a product page.

**Go Backend** is structured in three explicit layers following a dependency inversion pattern:

| Layer | Responsibility |
|---|---|
| **Transport** (`internal/transport/http`) | HTTP routing (Gin), request binding, middleware (CORS, TMA auth, JWT auth, admin auth), response mapping |
| **Usecase** (`internal/usecase`) | Business logic — perfume search, LLM recommendation, **aroma type scoring & matching**, cart, favourites, orders |
| **Infrastructure** (`internal/infrastructure`) | PostgreSQL repositories (pgx/v5), OpenRouter LLM client, OpenRouter aroma-type explainer, Telegram verifiers, JWT service, payment stub |

**Two parallel survey→recommendation paths now exist** in the Usecase layer:
- **RecommendationService** (legacy) — `POST /api/v1/survey`. Sends the full survey + candidate accords to the LLM, which does the classification itself. Still live, still routed.
- **AromaTypeService** (current primary flow) — `POST/GET /aroma-type/survey` (TMA and Web, both auth types). Classification (`ScoreSurvey`) is deterministic Go — 4-axis scoring (Amplifier/Transformer/Refiner/Reactor) with an unconditional override when `skin_reaction=yes_reacts`. The LLM (`AromaExplainer`) is called only afterward, only to generate Russian explanation text and pick 3 family labels from a fixed allowlist. `PerfumeFamilies` then matches the catalogue by gender and by accord-family stem (Cyrillic prefix match) to produce the "matches your aroma type" markers shown in the catalogue.

These are two independent code paths, not two versions of the same thing — both are reachable in production today.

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

Two independent survey flows are live in production and are documented separately below. They are not sequential versions of each other — both routes are currently reachable.

### Diagram A — Aroma Type Survey Flow (current primary flow)

Source: [`dynamic-view/aroma-type-flow.puml`](dynamic-view/aroma-type-flow.puml)

![Aroma Type Flow](dynamic-view/aroma-type-flow.svg)

> To regenerate the SVG from the PlantUML source: `plantuml -tsvg docs/architecture/dynamic-view/aroma-type-flow.puml`

This is the flow behind the Sprint's Aroma Type feature (`POST /aroma-type/survey`, both TMA and Web Shop). It is deliberately **not** "LLM classifies everything":

1. **Survey submission** — user answers 8 fixed questions (skin_feel, temperature, longevity, skin_reaction, hair_color, body_type, sweating, gender).
2. **Auth** — verified per origin (TMA initData HMAC or JWT Bearer), same middleware pattern as elsewhere.
3. **Deterministic scoring** — `ScoreSurvey()` computes 4 axis scores (Amplifier/Transformer/Refiner/Reactor) in plain Go, no LLM call. `skin_reaction=yes_reacts` is an unconditional override to Reactor.
4. **LLM call — explanation only** — the already-computed aroma type and its top factors are sent to OpenRouter; the LLM returns Russian explanation text and 3 family labels from a fixed allowlist. It is never asked to classify.
5. **Family/gender matching** — `FilterByGender` + `MatchingPerfumeIDs` (accord-stem prefix match) run against the full catalogue to mark which perfumes match the user's aroma type.
6. **Display** — profile screen with per-type colours and catalogue markers.

**Why this matters architecturally:** the LLM is off the classification path entirely. A model outage or slow response delays explanation text and catalogue markers, but never blocks computing the user's aroma type — a materially different availability profile than the legacy flow below.

### Diagram B — Legacy Full-LLM Recommendation Flow

Source: [`dynamic-view/recommend-flow.puml`](dynamic-view/recommend-flow.puml)

![Recommend Flow](dynamic-view/recommend-flow.svg)

> To regenerate the SVG from the PlantUML source: `plantuml -tsvg docs/architecture/dynamic-view/recommend-flow.puml`

This diagram documents `POST /api/v1/survey` (`RecommendationService` / `LLM Client`), which predates the Aroma Type feature and is still routed. It covers seven phases:

1. **Survey submission** — the TMA posts free-form survey answers (gender, accord preferences, occasions, budget) to `POST /api/v1/survey` with a Telegram initData header.
2. **Authentication** — HMAC-SHA256 verification of initData.
3. **Candidate fetch** — full perfume catalogue queried from PostgreSQL.
4. **Candidate filtering** — `filterCandidates()` narrows by gender and accord family; falls back to gender-only if fewer than 15 family matches.
5. **LLM call** — survey answers + candidate accords sent to OpenRouter (`gpt-4o-mini`), which returns a structured scent profile. **Here the LLM does the classification itself** — the opposite division of labour from Diagram A.
6. **Matching** — `Recommend()` scores candidates by accord overlap with the LLM's profile, selects top-N with reasons.
7. **Display** — TMA navigates to `/results`.

### Why both scenarios matter

Diagram B was the original core value proposition and remains live. Diagram A is the Sprint's new primary path and — per the aroma-type profile section now on the homepage — is the one most users hit first. Documenting them separately avoids the earlier diagram implying the LLM is the single point of classification for the whole product, which is no longer true.

### Architectural decisions and integration boundaries these diagrams help reason about

**LLM as an external dependency (risk) — different exposure per flow.**
In Diagram B, OpenRouter is on the critical classification path: a slow/unavailable LLM blocks the entire response. In Diagram A, OpenRouter is called only for explanation text and family labels *after* the aroma type is already known — a timeout there degrades UX (no explanation, no catalogue markers) but never blocks classification. This is a materially better availability posture for the newer flow, achieved without a fallback provider.

**QR-01 (latency p95 ≤ 200 ms) is NOT covered by either LLM call.**
The 200 ms threshold applies to catalogue and cart endpoints. Both the legacy survey endpoint and the aroma-type explainer call typically take 1–3 s. This is intentional and documented in `docs/quality-requirements.md`.

**Authentication enforcement at the transport layer.**
Both diagrams show auth verification happening inside the Go Backend before any DB query — the middleware pattern from the static view. Neither LLM call receives user identity.

**PostgreSQL as the single source of truth for perfume data.**
In both flows, filtering/matching operate on an in-memory slice from a single DB query — no second query after the LLM responds, avoiding a race between catalogue state at LLM-call time and match time.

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

### Known limitation

`docker-compose.yml` (dev) and `prod-compose.yml` (prod) diverge on Docker networking: dev publishes `db` on host port `5432:5432` and sets `network: host` at build time for `server`/`caddy`, while prod uses a named internal network (`internal`) with no exposed DB port. This was patched manually post-hoc (see `7027efe fix(devops): add network to docker compose`, `880e0f2 fix: additional fix for deploy`) rather than designed upfront. No topology change results — both still resolve to the three-container layout above — but the dev/prod compose files are not a straight diff of each other and should be reconciled if a fourth container is ever added.

---

## Architecture Decision Records

The five ADRs below correspond directly to structural choices visible in the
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
- **ADR-005** explains the YooKassa payment integration behind
  `POST /api/web/orders/:id/pay` and `POST /api/web/payments/webhook`, and why
  webhook notifications are verified by re-fetching payment status from the
  provider rather than trusting the notification body — supporting **QR-03**.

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
| [ADR-005](adr/0005-yookassa-payment-provider.md) | YooKassa as Payment Provider | Accepted |
