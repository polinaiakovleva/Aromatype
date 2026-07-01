# ADR-002 — Telegram-only Authentication for the Web Marketplace

**Status:** Accepted  
**Date:** 2026-07-01  
**Deciders:** AromaType development team

---

## Context

AromaType serves two frontend surfaces from a single backend:

1. **Telegram Mini App (TMA)** — embedded inside Telegram; users are already authenticated by the Telegram platform. The TMA passes `initData` (a signed query string) in the `X-Telegram-Init-Data` header.
2. **Web Shop** — a browser-based SPA that needs its own authentication mechanism.

The team evaluated three approaches for web-side authentication:

| Option | Description |
|---|---|
| **A — Email / password** | Classic username + password with sessions or JWTs. |
| **B — Third-party OIDC** | Login with Google, GitHub, Apple, etc. via OAuth 2.0 / OpenID Connect. |
| **C — Telegram-only auth** | Telegram Login Widget (browser) + TMA initData forwarding (in-app navigation). Both paths produce a backend-issued JWT. |

The team agreed on the following constraints early in the project:

- Every AromaType user already has a Telegram account (the entry point is the TMA bot).
- Adding a separate email/password identity system would require email verification, password reset flows, and additional PII storage — overhead disproportionate to the product stage.
- The team lacks the time and the legal framework to support multiple OIDC providers in a university project context.

---

## Decision

**Use Telegram as the sole identity provider for both the TMA and the web marketplace.**

Concretely, two sub-paths implement this:

### Path 1 — Telegram Login Widget (browser, standalone web visit)

The Web Shop frontend embeds the [Telegram Login Widget](https://core.telegram.org/widgets/login). On successful login the widget calls a JavaScript callback with a signed payload containing `id`, `first_name`, `auth_date`, `hash`, etc.

The frontend `POST`s this payload to `POST /api/web/auth/telegram`. The backend verifies the HMAC-SHA256 signature using the algorithm specified by Telegram:

```
secret_key = SHA-256(bot_token)          // raw bytes, NOT HMAC
data_check_string = sorted key=value pairs (excluding hash), joined with \n
expected_hash = hex(HMAC-SHA256(data_check_string, secret_key))
```

On successful verification (and freshness check — `auth_date` within 24 h), the backend issues a JWT (`sub = telegram_id`, `exp = 24 h`).

### Path 2 — TMA initData forwarding (in-app navigation to web shop)

When a TMA user clicks "Перейти в магазин", the frontend navigates with:

```
window.location.href = `${webOrigin}/?tg_init_data=${encodeURIComponent(initData)}`
```

The Web Shop's `AuthContext` detects the `tg_init_data` query parameter on load and calls `POST /api/web/auth/tma` with the raw initData string. The backend verifies it with the existing Mini App verifier (HMAC-SHA256 with `"WebAppData"` as the HMAC key — a different algorithm from the Login Widget). On success it issues the same JWT format, enabling seamless session transfer with no second login.

### JWT format

Both paths produce the same token:

```json
{ "sub": "<telegram_id>", "exp": "<now + 24h>", "iat": "<now>" }
```

All protected web routes (`/api/web/cart`, `/api/web/orders`, `/api/web/favorites`) require this token in the `Authorization: Bearer <token>` header. The `RequireWebAuth` middleware rejects absent or invalid tokens with exactly `HTTP 401 {"detail":"Не авторизован"}`.

---

## Consequences

### Positive

- **Zero extra credentials** — users never create a separate AromaType account; Telegram identity is sufficient and already trusted.
- **Unified user table** — both TMA and web shop resolve to the same `users.telegram_id`, so cart and favourites state is shared across both surfaces without any linking step.
- **Stateless backend** — JWTs are self-contained; the backend does not store sessions, which simplifies scaling and restart behaviour.
- **Security baseline** — Telegram's HMAC verification prevents forged login attempts. The 24-hour freshness check limits the replay window. The requirement is directly tested by **QRT-03** ([QR-03](../../../docs/quality-requirements.md#qr-03--authentication-enforcement)).

### Negative / Trade-offs

- **Telegram dependency** — users without a Telegram account cannot access the web shop. Acceptable for the current product (every user arrives via the TMA bot) but limits future audience expansion.
- **Two verification algorithms** — Login Widget and Mini App initData use different HMAC constructions. They are implemented in separate files (`web_verifier.go`, `verifier.go`) to keep the distinction explicit, but onboarding a new developer requires understanding both.
- **Token lifetime fixed at 24 h** — there is no refresh-token mechanism. Users must re-authenticate daily. This is an acceptable trade-off for a v1 web shop but should be revisited if session UX becomes a support issue.
- **OIDC not supported** — users who prefer login via Google or GitHub cannot use the web shop without also having Telegram. No change is planned at this stage.

---

## Alternatives Considered

**Option A — Email / password**  
Rejected: requires email verification, password reset, hashing, PII policy. Adds substantial scope for no user benefit (all users already have Telegram).

**Option B — OIDC (Google, GitHub, Apple)**  
Rejected: requires OAuth app registration, provider-specific callback endpoints, and linking multiple identities to a single AromaType user. Disproportionate to the team's capacity and timeline.

---

## Related

- [QR-03 — Authentication Enforcement](../../../docs/quality-requirements.md#qr-03--authentication-enforcement)
- [QRT-03 — Protected Routes Reject Unauthenticated Requests](../../../docs/quality-requirement-tests.md#qrt-03--protected-routes-reject-unauthenticated-requests)
- `backend/internal/infrastructure/telegram/web_verifier.go` — Login Widget verifier
- `backend/internal/infrastructure/telegram/verifier.go` — Mini App initData verifier
- `backend/internal/infrastructure/auth/jwt.go` — JWT issue / verify
- `backend/internal/transport/http/web_middleware.go` — `RequireWebAuth` middleware
