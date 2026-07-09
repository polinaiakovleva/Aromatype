# Customer Handover — AromaType

This document describes the **current actual** state of handover for AromaType, not
an aspirational future state. It is a maintained project asset and must be updated
whenever access details, deployment steps, limitations, or transition status change.

---

## Handover status (at a glance)

- **Handover level:** Ready for independent use — *preliminary, pending the Week 6
  transition-readiness meeting.* The product is deployed and fully functional, but the
  customer has not yet independently deployed, operated, or used it end to end.
- **Customer-confirmation status:** Not yet accepted — awaiting the Week 6 meeting
  where this document and the trial release are reviewed with the customer.
- **Last updated:** Sprint 4 / Week 6.

Both fields above must be revisited and finalized during and after that meeting
(recorded in [`reports/week6/README.md`](../reports/week6/README.md)), and again after
Sprint 5 transition work in Week 7 (`reports/week7/README.md`, not yet created).

---

## 1. What's transferred, delegated, or retained

| Asset | Current arrangement |
|---|---|
| GitLab repository (`n.ionov/aromatype`) | Retained by the team for the duration of the course. Transfer of ownership/maintainer access to the customer has **not** happened yet — **TODO (team to confirm with customer):** decide whether the customer wants direct repo access or continued team-mediated maintenance after the course. |
| Production VM (`APP_HOST`, currently a university-provisioned host) | Retained and operated by the team via SSH + `deploy.sh`. Not yet handed to the customer's own infrastructure. **TODO:** confirm whether the customer will host this themselves post-course, or whether continued team/university hosting is expected. |
| Telegram bot account (`@BotFather`-issued token, `VITE_TG_BOT_NAME`) | Currently owned by whoever holds the bot token in `.env` on the production server (team-controlled). If the customer wants to operate the Telegram presence independently, the bot must be recreated or transferred via `@BotFather`, and `TELEGRAM_BOT_TOKEN`/`VITE_TG_BOT_NAME` rotated accordingly. |
| YooKassa merchant account | **Not team-owned and cannot be** — YooKassa requires a registered legal entity (ИП/ООО) as the merchant, so this must be the customer's own account. Activation steps are in [§7](#7-payment-provider-activation) below. Until the customer registers one, checkout runs against the mock provider (no real charges). |
| OpenRouter (LLM) API key | Currently a team-held key (`LLM_API_KEY`) used to generate survey explanations. Continued team billing for this key is not a course-duration guarantee — the customer should plan to obtain and set their own key for continued operation post-course. |
| Admin bearer token (`ADMIN_SECRET`) | Currently team-held; gates catalogue-management endpoints (`/admin/perfumes*`). Rotate before or at transfer. |

---

## 2. Environment variables, configuration, and secrets

Full variable list and descriptions live in [`.env.example`](../.env.example) — copy it
to `.env` and fill in real values; never commit `.env`. No secret values are reproduced
here. Summary of what the customer needs to know about each group, without the values
themselves:

| Group | Variables | Who needs to hold this |
|---|---|---|
| Database | `DB_USER`, `DB_PASSWORD`, `DB_NAME` | Whoever operates the Postgres container — currently the team. |
| LLM | `LLM_API_KEY`, `LLM_BASE_URL`, `LLM_MODEL` | Whoever pays for OpenRouter usage — currently the team; should move to the customer for continued post-course operation. |
| Telegram | `TELEGRAM_BOT_TOKEN`, `VITE_TG_BOT_NAME`, `TMA_BASE_URL` | Whoever controls the bot via `@BotFather` — currently the team. |
| Web auth | `JWT_SECRET`, `WEB_ORIGIN` | Server operator; `JWT_SECRET` should be rotated on any ownership change since it signs all web session tokens. |
| Admin | `ADMIN_SECRET` | Whoever manages the catalogue. Rotate before handing to a new operator. |
| Payment | `PAYMENT_PROVIDER`, `YOOKASSA_SHOP_ID`, `YOOKASSA_SECRET_KEY` | Must be the customer's own YooKassa merchant credentials for real payments — see [§7](#7-payment-provider-activation). |
| Deployment | `APP_HOST`, `APP_PORT` | Whoever owns the production server. |

**Secret-handling rule the customer should keep following:** secrets live only in
`.env` on the server, never in source control, never in chat/screenshots. If any
credential is ever shared over an insecure channel (chat, email, screen share), rotate
it immediately rather than treating the exposure as low-risk.

---

## 3. Setup, deployment, recovery, and verification steps

The customer (or whoever operates the server going forward) must be able to run these
without team assistance. All commands are documented in [`README.md`](../README.md)
under **Local development** and **Deployment** — summarized here:

1. **First deploy:** copy `.env.example` → `.env`, fill in real values, then
   `docker compose -f prod-compose.yml up --build -d`, then seed the catalogue via the
   `/admin/perfumes/bulk` call shown in the README.
2. **Subsequent deploys:** `git pull` then re-run the same `docker compose ... up --build -d`
   command — no volume wipe needed for ordinary code changes.
3. **Schema changes:** Postgres only runs `docker-entrypoint-initdb.d` migrations on
   first container start against an empty volume. A new migration file added to
   `backend/migrations/` requires either a manual `psql` run against the existing
   database or a full volume recreation (`docker compose -f prod-compose.yml down -v`,
   ⚠️ **this deletes all data** — back up first).
4. **Verification after any deploy:** `GET /api/v1/health` should return `200` within
   seconds; this is also the automated QRT-02 check (see
   [docs/quality-requirement-tests.md](quality-requirement-tests.md)).
5. **Recovery:** the Postgres volume (`postgres_data`) is the only stateful data.
   Back it up regularly if this deployment is expected to hold real customer/order
   data going forward — there is currently no automated backup job.

---

## 4. Main documentation entry points

| Need | Document |
|---|---|
| First-time orientation, stack, run instructions | [`README.md`](../README.md) |
| This document — access, secrets, transition status | `docs/customer-handover.md` (this file) |
| Full architecture (static/dynamic/deployment views, ADRs) | [`docs/architecture/README.md`](architecture/README.md) |
| Testing strategy and coverage targets | [`docs/testing.md`](testing.md) |
| Quality requirements and their automated tests | [`docs/quality-requirements.md`](quality-requirements.md), [`docs/quality-requirement-tests.md`](quality-requirement-tests.md) |
| Sprint history and remaining planned work | [`docs/roadmap.md`](roadmap.md) |
| Manual acceptance test scenarios | [`docs/user-acceptance-tests.md`](user-acceptance-tests.md) |
| Team workflow / how changes get made | [`docs/development-process.md`](development-process.md) |
| Hosted documentation site (all of the above, browsable) | linked from `README.md` |
| AI coding agent conventions (if the customer continues development with AI tooling) | [`AGENTS.md`](../AGENTS.md) |
| Human contributor workflow (branching, MR/review process) | [`CONTRIBUTING.md`](../CONTRIBUTING.md) |
| Weekly Sprint reports (Sprint outcomes, trial-release/transition status over time) | [`reports/`](../reports/) |

---

## 5. Is the current documentation sufficient for this handover level?

**Mostly — one known gap remains, tracked as follow-up work, not hidden.**
`README.md` and `AGENTS.md` previously described an earlier product state (no
web-shop orders, no payment flow, no aroma-type system); both were rewritten during
Sprint 4 to reflect the actual current API surface (`/api/web/*` orders, payments,
aroma-type, web auth) and current handover-related links, and `CONTRIBUTING.md` was
created for the first time. `README.md`'s API reference and this document's §1–3
should now be consistent current sources of truth.

The remaining gap: **`docs/roadmap.md` has not yet been updated** for Sprint 4/5 and
`MVP v3` — it still frames real payment integration as future/planned work rather than
delivered. Scheduled to close before final transition in Week 7 (Assignment 6 Part 1,
item 14).

**Support still necessary at this handover level:** the team remains the primary
operator of the production server and the only holder of the LLM/Telegram/admin
credentials. Independent customer operation is not yet possible without either (a) a
credential handoff plus the customer registering their own YooKassa/OpenRouter
accounts, or (b) continued team-operated hosting.

---

## 6. Known limitations

- No automated database backups on the production VM.
- Real payments require the customer's own YooKassa merchant account (see §1); until
  registered, checkout runs in mock mode with no real charges.
- Schema migrations require manual intervention or volume recreation (no migration
  runner) — risky for a database already holding real order data.
- `internal/transport/http` test coverage and documentation currency gaps noted above
  are tracked, not yet fully closed.

---

## 7. Payment Provider Activation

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
