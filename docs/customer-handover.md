# Customer Handover — AromaType

This document describes the **current actual** handover state of AromaType for the
NeuroLife team. It reflects where the project stands today, not an aspirational
future state, and is kept current as access details, deployment steps, limitations,
or transition status change.

---

## Handover status

| Field | Status |
|-------|--------|
| **Handover level reached** | Ready for independent use *(pending the fixes below)* |
| **Customer-confirmation status** | Accepted with follow-up items |
| **Last confirmed with customer** | 10 July 2026 (Sprint 4 Review) |
| **Next confirmation checkpoint** | Monday, Week 7, 11:00 (confirmed with Mark) |

Mark's own words from the 10 July review: *"Make the fixes we discussed and we'll
take another look. Overall I like it so far — you've done solid work."* This is
recorded as a positive but conditional assessment — not yet final acceptance. See
[`reports/week6/sprint-review-summary.md`](../reports/week6/sprint-review-summary.md)
for full meeting detail.

---

## What has been transferred, delegated, or retained

| Item | Status |
|------|--------|
| GitLab repository access | Mark has agreed to add Misha (NeuroLife's technical contact) as **Owner** on the repository directly — this replaces a repository export/copy |
| Telegram bot (`@aromatype_bot`) | Currently owned by the development team's BotFather registration. **Not yet transferred** — pending decision on whether NeuroLife will register a new bot under their own account or take over this one |
| Production deployment | Currently running on a university-provided VM (`10.93.26.174`), accessible via a temporary `ngrok`-based HTTPS redirect for the TMA. **Not yet on customer-owned infrastructure** — pending domain and hosting decision from NeuroLife's side |
| OpenRouter (LLM) API key | Currently using a personal/test key belonging to the development team. **Requested from Misha, not yet received** — Mark specifically instructed the team not to limit the request to the mini model variant |
| Domain and HTTPS | **Requested from Misha, not yet received.** Currently blocked on this — the TMA cannot move off the temporary ngrok redirect until a real domain is provided |
| Payment provider (Yookassa) | A full Yookassa API integration has been implemented (see `docs/architecture/adr/` for the relevant ADR) but has not been tested against a live API, since it requires a registered business account (ИП/ООО) that the development team does not have. **Retained as team-implemented, customer-activated** — see activation steps below |

---

## Configuration the customer must know about

The following environment variables control the current deployment. **Do not commit
real values for any of these to the repository** — they are documented here by name
and purpose only.

| Variable | Purpose | Current status |
|----------|---------|-----------------|
| `TELEGRAM_BOT_TOKEN` | Authenticates the bot with Telegram's Bot API | Development team's token; ownership transfer pending |
| `TMA_BASE_URL` | Public HTTPS URL the Telegram Mini App loads from | Currently a temporary ngrok URL; must be updated to the production domain once received |
| `WEB_ORIGIN` | Public HTTPS URL of the web shop | Same as above |
| `OPENROUTER_API_KEY` | Authenticates LLM requests (aroma type explanations) | Personal/test key; production key requested from Misha |
| `JWT_SECRET` | Signs web-shop authentication tokens | Generated locally; should be rotated to a new secret value before customer-side production use |
| `PAYMENT_PROVIDER` | Switches between `mock` (default, no real transactions) and `yookassa` (real transactions) | Currently `mock` |
| `YOOKASSA_SHOP_ID` / `YOOKASSA_SECRET_KEY` | Required only when `PAYMENT_PROVIDER=yookassa` | Not set — see activation steps below |

Full `.env.example` is in the repository root and lists every variable with inline
comments explaining each one.

---

## Setup, deployment, and verification steps

### Running the current deployment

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

### Connecting a production domain (once received from Misha)

1. Point a DNS A-record at the server's IP
2. Update `Caddyfile` to use the real domain instead of the current IP/port block
   (Caddy will automatically obtain a Let's Encrypt certificate)
3. Update `TMA_BASE_URL` and `WEB_ORIGIN` in `.env` to `https://<domain>`
4. Update the Mini App URL in BotFather (`/mybots` → this bot → Bot Settings → Menu Button)
5. Restart all services

---

## Main documentation entry points

| Document | Purpose |
|----------|---------|
| [README.md](../README.md) | Repository front page — what the product is, how to access it |
| [docs/architecture/README.md](./architecture/README.md) | System architecture (static/dynamic/deployment views, ADRs) |
| [docs/development-process.md](./development-process.md) | Git workflow, branching, review process, configuration management |
| [docs/roadmap.md](./roadmap.md) | Sprint-by-Sprint delivery history and remaining course-scope work |
| [docs/definition-of-done.md](./definition-of-done.md) | Quality standard maintained throughout the project |
| [docs/testing.md](./testing.md) | Testing strategy, coverage, CI status |
| [Hosted documentation site](http://aromatype-86047c.pages.pg.innopolis.university) | All of the above, browsable |
| [CONTRIBUTING.md](../CONTRIBUTING.md) | How to contribute code changes |
| [AGENTS.md](../AGENTS.md) | Guidance for AI coding agents working in this repository |

For day-to-day operation and troubleshooting, the backend logs
(`docker compose logs server`) and the `/api/v1/health` endpoint are the first places
to check if something isn't working.

---

## Known limitations at this handover point

- No production domain yet — TMA relies on a temporary ngrok redirect
- Payment provider is in mock mode — no real transactions are processed
- Checkout email/phone fields did not surface validation errors clearly to the user;
  a fix was scoped for Sprint 5 following the 10 July review
- Search matches fragrance name/brand only, not scent notes or keywords
- `internal/transport/http` test coverage is at 29.2%, marginally below the team's
  30% threshold (documented, non-blocking exception)
- Bot ownership (Telegram token) has not yet been transferred to NeuroLife

---

## Is the current documentation sufficient?

As of 10 July 2026, Mark reviewed the handover documentation directly during the
Sprint 4 Review and confirmed it covers what is required for the course assignment.
He agreed to have Misha (technical contact) review it further for completeness once
given repository access, rather than requesting additional content from the team at
this time.

**Support still necessary:** the team remains available through the end of Week 7 to
answer questions, apply the domain/API-key configuration once received from Misha,
and address the follow-up items listed above.