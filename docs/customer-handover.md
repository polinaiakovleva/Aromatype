# Customer Handover — AromaType

This document describes the **final** handover state of AromaType for the
NeuroLife team, as confirmed at the end of the course.

---

## Handover status

| Field | Status |
|-------|--------|
| **Handover level reached** | Ready for independent use |
| **Customer-confirmation status** | Accepted |
| **Final confirmation** | 15 July 2026 (Sprint 5 final call) |

Mark's own words from the 10 July Sprint 4 Review: *"Overall I like it so far —
you've done solid work."* And his final confirmation on 15 July: *"You fix what you
just mentioned, hand over access to Misha, and that's it — the work is complete."*

See [`reports/week6/sprint-review-summary.md`](../reports/week6/sprint-review-summary.md)
and [`reports/week7/sprint-review-summary.md`](../reports/week7/sprint-review-summary.md)
for full meeting detail.

---

## What has been transferred, delegated, or retained

| Item | Status |
|------|--------|
| GitLab repository access | Misha (NeuroLife's technical contact) has been added as **Owner** on the repository |
| Telegram bot (`@aromatype_bot`) | Ownership transfer discussed with NeuroLife; the team remains available to complete the BotFather transfer as needed |
| Production deployment | Running on production infrastructure at the configured domain, with a valid HTTPS certificate |
| OpenRouter (LLM) API key | Production key received from Misha and configured |
| Domain and HTTPS | Production domain connected and serving the TMA and web shop over HTTPS |
| Payment provider (Yookassa) | A full Yookassa API integration has been implemented (see `docs/architecture/adr/` for the relevant ADR). Currently running in mock mode by default; ready for NeuroLife to activate with their own Yookassa merchant account — see activation steps below |

---

## Configuration the customer must know about

The following environment variables control the deployment. **Do not commit real
values for any of these to the repository** — they are documented here by name and
purpose only.

| Variable | Purpose | Status |
|----------|---------|--------|
| `TELEGRAM_BOT_TOKEN` | Authenticates the bot with Telegram's Bot API | Configured |
| `TMA_BASE_URL` | Public HTTPS URL the Telegram Mini App loads from | Set to the production domain |
| `WEB_ORIGIN` | Public HTTPS URL of the web shop | Set to the production domain |
| `OPENROUTER_API_KEY` | Authenticates LLM requests (aroma type explanations) | Production key configured |
| `JWT_SECRET` | Signs web-shop authentication tokens | Configured; rotate periodically as standard practice |
| `PAYMENT_PROVIDER` | Switches between `mock` (default, no real transactions) and `yookassa` (real transactions) | Currently `mock` — see activation steps to switch |
| `YOOKASSA_SHOP_ID` / `YOOKASSA_SECRET_KEY` | Required only when `PAYMENT_PROVIDER=yookassa` | Not set — required only when NeuroLife activates real payments |

Full `.env.example` is in the repository root and lists every variable with inline
comments explaining each one.

---

## Setup, deployment, and verification steps

### Running the deployment

The product runs via Docker Compose (`docker-compose.yml` in the repository root):

```bash
docker compose up -d --build
```

This starts four services: `db` (PostgreSQL), `server` (Go backend + Telegram bot),
and `caddy` (reverse proxy / HTTPS termination).

### Verifying it's healthy

```bash
curl https://<TMA_BASE_URL>/api/v1/health
```

Should return HTTP 200. Also check the bot responds to `/start` in Telegram.

### Activating the real payment provider (when ready)

1. Register a Yookassa merchant account (requires ИП or ООО registration)
2. Obtain `shop_id` and `secret_key` from the Yookassa dashboard
3. Set on the production server:
   ```
   PAYMENT_PROVIDER=yookassa
   YOOKASSA_SHOP_ID=<your shop id>
   YOOKASSA_SECRET_KEY=<your secret key>
   ```
4. Restart the backend service: `docker compose up -d --force-recreate server`
5. Configure the webhook URL in the Yookassa dashboard to point to
   `https://<your-domain>/api/web/payments/webhook`

The Yookassa integration has been implemented per official API documentation but has
not been tested against a live API. Test thoroughly with small transactions before
going fully live.

---

## Main documentation entry points

| Document | Purpose |
|----------|---------|
| [README.md](../README.md) | Repository front page — what the product is, how to access it |
| [docs/architecture/README.md](./architecture/README.md) | System architecture (static/dynamic/deployment views, ADRs) |
| [docs/development-process.md](./development-process.md) | Git workflow, branching, review process, configuration management |
| [docs/roadmap.md](./roadmap.md) | Sprint-by-Sprint delivery history and final course-end state |
| [docs/definition-of-done.md](./definition-of-done.md) | Quality standard maintained throughout the project |
| [docs/testing.md](./testing.md) | Testing strategy, coverage, CI status |
| [Hosted documentation site](http://aromatype-86047c.pages.pg.innopolis.university) | All of the above, browsable |
| [CONTRIBUTING.md](../CONTRIBUTING.md) | How to contribute code changes |
| [AGENTS.md](../AGENTS.md) | Guidance for AI coding agents working in this repository |

For day-to-day operation and troubleshooting, the backend logs
(`docker compose logs server`) and the `/api/v1/health` endpoint are the first places
to check if something isn't working.

---

## Known limitations at final handover

- Payment provider is in mock mode by default — no real transactions are processed
  until NeuroLife activates their own Yookassa merchant account (see activation
  steps above)
- Bot ownership (Telegram token) transfer to NeuroLife's own account remains
  available to complete on request
- `internal/transport/http` test coverage is at 29.2%, marginally below the team's
  30% threshold (documented, non-blocking exception)

---

## Final confirmation

Mark reviewed the handover documentation, the production deployment, and the
completed Sprint 4/5 follow-up items, and gave explicit final confirmation on 15
July 2026 that the work is complete. **Handover level: Ready for independent use.
Customer-confirmation status: Accepted.**

The team remains available for any follow-up questions after course completion.