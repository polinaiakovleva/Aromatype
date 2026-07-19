# Roadmap — AromaType

This roadmap tracks AromaType's evolution Sprint by Sprint through the end of the
course. It links to issues and milestones for detail rather than duplicating the
full backlog — see [`docs/user-stories.md`](./user-stories.md) for the current story
index.

---

## Sprint 1 — TMA core flow + Web shop foundation ✅ Done

- **Milestone:** [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1)
- **Dates:** 15 June 2026 — 21 June 2026
- **Sprint Goal:** Deliver the complete TMA recommendation flow integrated with the
  web shop foundation (launch → survey → AI scent profile → recommendations → Buy →
  catalogue → Telegram auth → cart).
- **Outcome:** MVP v1 delivered — US-01–07, US-13–17, US-19, US-22.

---

## Sprint 2 — Quality, testing, and checkout ✅ Done

- **Milestone:** [Sprint 2](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/2)
- **Dates:** 22 June 2026 — 28 June 2026
- **Sprint Goal:** Deliver automated test coverage for critical backend and frontend
  modules, implement quality gates in CI, address customer feedback from the Sprint 1
  Review, and deliver the stubbed checkout flow.
- **Outcome:** QR-01–03 and QRT-01–03 defined and automated, staticcheck added to CI,
  UI fixes from customer feedback, seamless TMA↔web-shop auth foundation.

---

## Sprint 3 — Aroma Type System v2 + architecture documentation ✅ Done

- **Milestone:** [Sprint 3](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/3)
- **Dates:** 29 June 2026 — 5 July 2026
- **Sprint Goal:** Deliver a scientifically-grounded aroma type classification system
  (MVP v2), document the system's architecture (static, dynamic, deployment views and
  ADRs), and respond to Sprint 2 customer feedback on survey methodology and checkout.
- **Outcome (MVP v2 delivered):**
  - Deterministic aroma type classification (Amplifier / Transformer / Refiner /
    Reactor) from 8 survey questions, decoupled from the LLM
  - LLM used only for generating the plain-language explanation and family
    recommendations, not for classification — improves availability
  - Concrete fragrance recommendations matched by family + gender, reusing the
    existing catalogue matching logic
  - "Match your aroma type" visual markers on catalogue cards
  - Aroma type persistence with a "Retake test" option
  - Catalogue pagination (40 items/page) with infinite scroll and navigation-persistent
    state
  - Bot welcome message with generated logo and WebApp deep-link buttons (survey / shop)
  - Checkout payment stub (US-20)
  - Full architecture documentation (static/dynamic/deployment views, ADR-001–004),
    `docs/development-process.md`, hosted documentation site

---

## Sprint 4 (Week 6) — Trial release + transition readiness ✅ Done

- **Milestone:** [Sprint 4](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/4)
- **Dates:** 6 July 2026 — 12 July 2026
- **Sprint Goal:** Deliver a stable trial/handover-candidate release, review the
  customer-facing documentation set with Mark, and respond to Sprint 3 Review
  feedback (checkout input validation, search).
- **Outcome:**
  - Checkout input validation feedback for invalid email/phone
  - `docs/customer-handover.md`, `CONTRIBUTING.md`, `AGENTS.md` created
  - Root `README.md` rewritten as the project's real front page
  - Customer (Mark) reviewed the product live and the handover documentation on
    10 July 2026 — see [`reports/week6/sprint-review-summary.md`](../reports/week6/sprint-review-summary.md)

---

## Sprint 5 (Week 7) — Final transition + MVP v3 ✅ Done

- **Milestone:** [Sprint 5](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/5)
- **Dates:** 13 July 2026 — 19 July 2026
- **Sprint Goal:** Complete the actual transition to NeuroLife — connect the
  production domain and LLM API key, confirm repository access for Misha, close
  remaining Sprint 4 follow-up items, and deliver MVP v3 as the final course version.
- **Outcome:**
  - Production domain and OpenRouter API key connected and configured
  - Misha (NeuroLife's technical contact) confirmed as GitLab repository Owner
  - Final transition-confirmation call held with Mark on 15 July 2026 — see
    [`reports/week7/sprint-review-summary.md`](../reports/week7/sprint-review-summary.md)
  - **Final handover level: Ready for independent use. Final customer-confirmation
    status: Accepted.**
  - MVP v3 released as the final course version

This was the final Sprint for the course. Work beyond this point (e.g. real payment
provider activation, order/recommendation history) depends entirely on NeuroLife's
own decisions after course completion — see
[`docs/customer-handover.md`](./customer-handover.md) for what has been handed off
as ready-to-activate versus what remains as a customer decision.

---

## Explicitly out of scope for the course

| Story | Reason |
|-------|--------|
| US-11: Admin panel | Catalogue seeded manually; not core product value |
| US-08 (removed): Share recommendation card | Not confirmed by client |
| US-09 (removed): Survey for gift recipient | No confirmed demand |
| US-12 (removed): Sample ordering | Requires logistics out of course scope |
| US-10, US-18: Recommendation/order history | Not reached within the course timeline; noted as a customer follow-up option, not committed |
| Real Yookassa activation | Implemented and ready, but requires the customer to register a business account — outside the team's control and outside the course's scope to complete |

---

## Course-end state

AromaType reached its final course version, MVP v3, at the end of Sprint 5. All
quality gates, tests, and architecture documentation established from Assignment 4
onward remain active. The final handover level (**Ready for independent use**) and
customer-confirmation status (**Accepted**) are recorded in
[`docs/customer-handover.md`](./customer-handover.md) and
[`reports/week7/README.md`](../reports/week7/README.md).

Known carried-over items at course end:
- `internal/transport/http` test coverage at 29.2%, documented exception
- Dev/prod `docker-compose` network configuration divergence, documented in
  [docs/architecture/README.md](./architecture/README.md)
- Payment provider remains in mock mode; real Yookassa activation is a customer
  decision post-course, per `docs/customer-handover.md`