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
