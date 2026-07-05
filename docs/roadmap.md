# Roadmap — AromaType

This roadmap tracks the planned evolution of AromaType Sprint by Sprint. It links to
issues and milestones for detail rather than duplicating the full backlog — see
[`docs/user-stories.md`](./user-stories.md) for the current story index.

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

## Sprint 3 — Aroma Type System v2 + architecture documentation (current)

- **Milestone:** [Sprint 3](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/3)
- **Dates:** 29 June 2026 — 5 July 2026
- **Sprint Goal:** Deliver a scientifically-grounded aroma type classification system
  (MVP v2), document the system's architecture (static, dynamic, deployment views and
  ADRs), and respond to Sprint 2 customer feedback on survey methodology and checkout.
- **Focus / expected outcome:** Replace the ad-hoc survey scoring with a deterministic,
  research-based classification (see `aroma_type_research.pdf`), keep the LLM off the
  classification critical path (used only for explanation text), add gender-aware
  fragrance filtering, paginate the catalogue, and produce the Assignment 5 maintained
  architecture documentation set.
- **Planned items:** [Sprint 3 board](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards?milestone_title=Sprint+3) —
  aroma type scoring engine, LLM explainer, catalogue match markers, gender filtering,
  checkout completion, static/dynamic/deployment architecture views, ADR-001–004,
  `docs/development-process.md`, hosted documentation site.

### MVP v2 scope delivered this Sprint

- Deterministic aroma type classification (Amplifier / Transformer / Refiner / Reactor)
  from 8 survey questions, decoupled from the LLM
- LLM used only for generating the plain-language explanation and family
  recommendations, not for classification — improves availability (QR-03 dependency
  reduced)
- Concrete fragrance recommendations matched by family + gender, reusing the existing
  catalogue matching logic
- "Match your aroma type" visual markers on catalogue cards
- Aroma type persistence with a "Retake test" option
- Catalogue pagination (40 items/page) with infinite scroll and state persistence
  across navigation
- Bot welcome message with generated logo and WebApp deep-link buttons (survey / shop)
- Checkout payment stub (US-20)

---

## MVP v3 — Real payment integration + retention features (next)

**Status:** Planned, not yet started

| Story | Title |
|-------|-------|
| US-10 | View recommendation history |
| US-18 | View order history |
| US-21 | Loading and error states |
| — | Real payment provider integration behind the existing checkout stub |
| — | Close the `internal/transport/http` coverage gap (29.2% → 30%+) |

Depends on a payment provider decision with the client (Mark / NeuroLife). The US-20
checkout stub will be replaced with a real provider integration in this phase without
requiring UI changes.

---

## Explicitly out of scope for the course

| Story | Reason |
|-------|--------|
| US-11: Admin panel | Catalogue seeded manually; not core product value |
| US-08 (removed): Share recommendation card | Not confirmed by client |
| US-09 (removed): Survey for gift recipient | No confirmed demand |
| US-12 (removed): Sample ordering | Requires logistics out of course scope |

---

## Continuing quality and architecture work

- Quality requirements, QRTs, CI checks, and coverage thresholds established in
  Sprint 2 remain active and are extended, not replaced, in Sprint 3 (see
  [docs/testing.md](./testing.md)).
- Architecture documentation introduced in Sprint 3
  ([docs/architecture/README.md](./architecture/README.md)) must be kept current as
  the product evolves — the Definition of Done requires it for future architecturally
  significant changes.
- MVP version is tracked per-issue via `mvp-v1` / `mvp-v2` labels in GitLab.
- Known infrastructure debt: dev/prod `docker-compose` network configuration has
  diverged (see [docs/architecture/README.md](./architecture/README.md) deployment
  notes); reconciling this is recommended before adding further containers.