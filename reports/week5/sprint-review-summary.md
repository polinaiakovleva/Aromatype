# Sprint Review Summary — Sprint 2 (Week 5)

## Meeting details

| Field | Value |
|-------|-------|
| Date | 2026-07-01 |
| Platform | Yandex Telemost (online) |
| Recording | Pending — to be confirmed with customer |

## Sprint Goal

Ship MVP v2: resolve UAT failures from Sprint 1, add checkout stub, deliver quality requirements with automated integration tests and CI, publish architecture docs.

## What was demonstrated

1. **Seamless TMA → web shop auth** — user authenticated in TMA is automatically logged into the web shop via `tg_init_data` forwarding; no second Telegram Login Widget prompt.
2. **Checkout page** — cart → "Proceed to checkout" → phone number input → confirmation screen. Payment is a stub; no real transaction processed.
3. **Fixed navigation** — cart in primary nav position; favourites accessible from profile icon.
4. **Cart session fix** — cart is cleared when user logs out; cannot view another user's cart.
5. **Image fixes** — all fragrance cards show square images with consistent aspect ratio.
6. **CI pipeline** — live CI run shown; unit tests and integration tests passing on every MR.

## Customer verdict

> _(To be filled after Sprint Review meeting with @pavorkmert)_

## Issues raised

> _(To be filled after Sprint Review meeting)_
