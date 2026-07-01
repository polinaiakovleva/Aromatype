# ADR-004 — JWT for Web Marketplace Authentication

- **Status**: Accepted
- **Date**: 2026-07-01
- **Addresses**: QR-03 (security / confidentiality)

## Context

The web frontend cannot use Telegram Mini App `initData` for authentication because it runs
in a browser context outside the Telegram client. When a user visits the web shop directly
(not via the TMA "Go to Shop" button), no `initData` is available.

The backend needs a stateless, verifiable identity token that:
1. Is issued only after the user has proven Telegram identity (via the Login Widget or TMA
   initData forwarding).
2. Can be validated on every request without a database lookup.
3. Carries only the minimum necessary claim (`telegram_id`) for user resolution.

Options considered:

| Option | Description |
|---|---|
| **A — Server-side sessions** | Issue a session ID, store session data in Redis or PostgreSQL, look up on every request. |
| **B — HS256 JWT (symmetric)** | Issue a signed token; verify using a shared secret stored in config. No server-side state. |
| **C — RS256 JWT (asymmetric)** | Issue a signed token using a private key; verify with the public key. Enables multi-service verification without sharing the secret. |

## Decision

**Issue HS256 JWTs with a 24-hour expiry after successful Telegram identity verification.**

Implementation in `backend/internal/infrastructure/auth/jwt.go`:
- Algorithm: `HS256` (HMAC-SHA256)
- Claims: `sub` = Telegram user ID (string), `exp` = 24 h from issue, `iat` = issue time
- Secret: loaded from `JWT_SECRET` env var at startup; startup is fatal if the var is empty
- Middleware: `RequireWebAuth` in `backend/internal/transport/http/web_middleware.go`
  validates the token and sets `web_telegram_id` in the Gin context before any handler runs

All protected web routes (`/api/web/cart`, `/api/web/orders`, `/api/web/favorites`) require
this token. Absent or invalid tokens receive exactly `HTTP 401 {"detail":"Не авторизован"}`.

## Consequences

**Positive:**
- Stateless — no session store (Redis, Memcached) required; the backend can restart without
  invalidating existing tokens.
- QR-03 is directly satisfied: `RequireWebAuth` middleware runs before handler code; there
  is no path to reach protected data without a valid token. This is tested by QRT-03.
- Simple rotation: rotating `JWT_SECRET` immediately invalidates all outstanding tokens,
  which is useful for emergency revocation.
- No infrastructure dependency beyond the existing PostgreSQL instance.

**Negative / risks:**
- Token theft — if a JWT is stolen (XSS, network interception), the attacker has 24-hour
  access. Mitigated by HTTPS-only deployment (Caddy enforces TLS) and no token storage in
  `localStorage` (stored in `sessionStorage` or memory in the frontend).
- No refresh-token mechanism — users must re-authenticate every 24 hours. Acceptable for
  MVP; should be revisited if session UX becomes a support issue.
- Symmetric secret — the same secret is used to issue and verify tokens. A compromised
  `JWT_SECRET` allows forging tokens for any Telegram ID. Mitigation: the secret is
  generated with `openssl rand -hex 32` and stored only in `.env` (never committed).
- RS256 (asymmetric) was not chosen because there is only one service verifying tokens;
  the extra complexity of key-pair management provides no benefit at this scale.

## Alternatives considered

| Alternative | Why rejected |
|---|---|
| Server-side sessions (Redis) | Adds an infrastructure dependency (Redis); requires sticky sessions or shared session store in multi-replica setups. Adds operational complexity for no benefit at current scale. |
| RS256 JWT | No multi-service token verification needed; key-pair management adds setup complexity with no benefit given single-service deployment. |
| Cookie-based sessions | Requires CSRF protection; cross-origin cookie policies conflict with the TMA-to-web-shop navigation pattern. |
