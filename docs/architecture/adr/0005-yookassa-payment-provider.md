# ADR-005 — YooKassa as Payment Provider

- **Status**: Accepted
- **Date**: 2026-07-07
- **Addresses**: QR-03 (security / confidentiality)

## Context

The `PaymentProvider` interface (`backend/internal/usecase/ports.go`) was defined as a
placeholder from the start — orders were created in `pending` status with no way to
actually collect payment. A real provider was needed to move orders to `paid`.

The order flow is split into two steps: `POST /api/web/orders` creates a `pending` order,
and a separate `POST /api/web/orders/:id/pay` initiates payment for it. This lets the
client retry payment for the same order (network failure, abandoned checkout, expired
payment session) without creating duplicate order rows — the alternative, folding payment
creation into order creation, leaves an orphaned `pending` order with no way to pay for
it if the provider call fails mid-request.

Options considered for the provider itself:

| Option | Description |
|---|---|
| **A — Stripe** | Widely used outside Russia; requires a foreign legal entity to onboard. |
| **B — YooKassa** | Dominant RU payment gateway; test mode available without a legal entity; redirect-flow checkout. |
| **C — Keep the stub** | No real payments; blocks the assignment's requirement to demonstrate an integration. |

## Decision

**Integrate YooKassa using its plain REST API (no SDK), via a redirect-flow payment.**

Implementation in `backend/internal/infrastructure/payment/yookassa.go`:
- `CreatePayment` calls `POST /v3/payments` with HTTP Basic Auth (`shop_id:secret_key`),
  a fresh `Idempotence-Key` per request, `confirmation.type=redirect`, and
  `metadata.order_id` to correlate the payment back to the local order row.
- `GetPayment` calls `GET /v3/payments/{id}` — used to re-fetch the authoritative status
  when a webhook notification arrives, rather than trusting the webhook body directly.
  YooKassa does not sign webhook payloads (unlike Stripe's HMAC signatures), so re-fetching
  from the API is the documented way to verify a notification is genuine.
- `backend/internal/usecase/order_service.go`'s `Pay` method looks up the order, requires
  `status == pending`, calls `CreatePayment`, and stores `provider`/`provider_ref` on the
  order row — the order status itself stays `pending` until the webhook confirms it.
- `ConfirmPayment` (invoked by the `POST /api/web/payments/webhook` handler) re-fetches the
  payment by `provider_ref`, maps `succeeded → paid` / `canceled → failed`, and ignores
  anything else — including unrecognised `provider_ref` values, so a replayed or unrelated
  webhook cannot affect an order it doesn't own.
- `YOOKASSA_SHOP_ID` / `YOOKASSA_SECRET_KEY` are loaded from env in
  `backend/internal/config/config.go`. If either is empty, `main.go` falls back to the
  existing `StubProvider`, which returns an error on every call — payment is simply
  unavailable rather than failing at startup.

## Consequences

**Positive:**
- No SDK dependency — `net/http` + `encoding/json` only, consistent with the project's
  existing LLM client (`internal/infrastructure/llm/client.go`), which follows the same
  pattern for an external JSON API.
- Idempotence-Key makes `Pay` safely retryable: calling it again for the same still-`pending`
  order creates a new payment attempt without any risk of double-charging from YooKassa's
  side, and without inserting a duplicate order row.
- Webhook verification via re-fetch is stronger than trusting the webhook body: even if an
  attacker can guess or forge a webhook POST, the resulting `ConfirmPayment` call still asks
  YooKassa directly what the real status is before touching the database.
- Order status is decoupled from the redirect — the frontend `return_url` only lands the
  user back on `/orders`, which re-reads status from the backend rather than assuming
  success from the redirect itself.

**Negative / risks:**
- No IP allowlist check on the webhook endpoint (YooKassa publishes a list of source IPs).
  Any request can hit `POST /api/web/payments/webhook`, but it can only change an order's
  status if it also knows a `provider_ref` that YooKassa itself confirms as `succeeded` —
  the re-fetch means a spoofed webhook body alone cannot forge a paid order. IP filtering
  would add defense in depth and should be revisited before a non-test deployment.
- Test mode only — no production `shop_id`/`secret_key` has been provisioned. Switching to
  production requires only an env var change, not a code change.
- No refund flow implemented; `OrderStatusRefunded` exists in the domain model but nothing
  currently transitions an order into it.
- A `pending` order with no attached `provider_ref` (payment never started, or the create
  call failed) has no automatic expiry/cleanup — it stays `pending` until the user cancels
  it or retries payment.

## Alternatives considered

| Alternative | Why rejected |
|---|---|
| Stripe | Requires a foreign legal entity for onboarding; YooKassa test mode is available immediately without one, and is the standard choice for a RU-market shop. |
| Folding payment creation into `POST /orders` (single-endpoint flow) | Simpler client-side, but a provider-call failure mid-request leaves an order permanently stuck `pending` with no retry path short of creating a brand-new order. The two-step flow gives a dedicated, retryable `Pay` action. |
| Trusting the webhook body's `status` field directly | YooKassa does not HMAC-sign webhooks; trusting the body would let anyone who can reach the endpoint mark arbitrary orders paid by guessing a `provider_ref`. Re-fetching via `GetPayment` closes that gap. |
