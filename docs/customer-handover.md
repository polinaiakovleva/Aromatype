# Customer Handover Notes

## Payment Provider Activation

The checkout flow currently uses a mock payment provider (`PAYMENT_PROVIDER=mock`,
the default) — orders can be created and "paid" end to end for demo and testing
purposes, but no real payment processing occurs. A real YooKassa integration
(`backend/internal/infrastructure/payment/yookassa.go`) is implemented per the
official API docs and is ready to activate:

1. Register a YooKassa merchant account (requires an ИП or ООО registration).
2. Obtain `shop_id` and `secret_key` from the YooKassa dashboard.
3. Set these environment variables on the production server:
   ```
   PAYMENT_PROVIDER=yookassa
   YOOKASSA_SHOP_ID=<your shop id>
   YOOKASSA_SECRET_KEY=<your secret key>
   ```
4. Restart the backend service.
5. Configure the webhook URL in your YooKassa dashboard to point to:
   `https://<your-domain>/api/web/payments/webhook`

If `PAYMENT_PROVIDER=yookassa` is set without valid credentials, the backend
logs a warning at startup and falls back to the mock provider — it will never
crash on missing payment config.

### Why the webhook doesn't use IP allow-listing

YooKassa does not cryptographically sign webhook payloads, so the backend
never trusts a webhook body directly. Instead, on every webhook call it
re-fetches the authoritative payment status from YooKassa's
`GET /v3/payments/{id}` before updating the order (see
[ADR-005](architecture/adr/0005-yookassa-payment-provider.md)). This is
stronger than an IP allow-list, which YooKassa does not commit to keeping
stable, and requires no extra configuration to activate.

The mock provider has no live webhook sender — the mock checkout page calls
the same `/api/web/payments/webhook` endpoint directly with its own
`provider_ref` once the user clicks "Pay", so switching providers requires no
changes to the webhook handler itself.

We recommend testing the real integration thoroughly with YooKassa's published
test cards (e.g. `5555 5555 5555 4444`, any future expiry/CVC) before taking
real payments.
