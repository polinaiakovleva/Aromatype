# AromaType — Week 5 Report

**Project:** AromaType — AI-powered personalised fragrance recommendations (Telegram Mini App + Web Shop)
**License:** [MIT](../../LICENSE)

This is the canonical public Week 5 report and submission index for Assignment 5.

---

## Table of contents

- [AromaType — Week 5 Report](#aromatype--week-5-report)
  - [Table of contents](#table-of-contents)
  - [Sprint Overview](#sprint-overview)
  - [Customer Feedback Response](#customer-feedback-response)
  - [Delivered MVP v2](#delivered-mvp-v2)
  - [Development Process](#development-process)
  - [Architecture](#architecture)
    - [Summary](#summary)
  - [Quality Requirements and ADR Traceability](#quality-requirements-and-adr-traceability)
  - [Testing and CI Status](#testing-and-ci-status)
  - [Release and Changelog](#release-and-changelog)
  - [Product Access](#product-access)
  - [UAT Results](#uat-results)
  - [Sprint Review](#sprint-review)
  - [Hosted Documentation Site](#hosted-documentation-site)
  - [Contribution Traceability](#contribution-traceability)
  - [Product Status and Next Steps](#product-status-and-next-steps)
  - [Report Documents](#report-documents)

---

## Sprint Overview

- **Sprint milestone:** [Sprint 3](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/3)
- **Sprint Goal:** Deliver a scientifically-grounded aroma type classification system
  (MVP v2), document the system's architecture (static, dynamic, deployment views and
  ADRs), and respond to Sprint 2 customer feedback on survey methodology and checkout.
- **Sprint dates:** 29 June 2026 — 5 July 2026
- **Total Sprint size:** 68 Story Points *(estimated retroactively per issue type/complexity — see note below)*

*Story Points were not consistently recorded on Sprint 3 issues at creation time;
the total above is a retroactive estimate based on issue type and complexity, not a
sum of points recorded during Sprint Planning. This is flagged as a process gap to
fix going forward — see reports/week5/retrospective.md.*

- **Product Backlog board:** [View board](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards)
- **Sprint Backlog board:** [Sprint 3](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards?milestone_title=Sprint+3)

---

## Customer Feedback Response

Feedback originally received during the Sprint 1 Review with Mark (@pavorkmert),
addressed this Sprint:

| Feedback point | Resulting PBI | Status | Response |
|---|---|---|---|
| Survey methodology must be scientifically grounded | Feature: Aroma type methodology | ✅ Done | Rebuilt classification as a deterministic scoring engine based on a physiological research brief (skin type, temperature, fragrance longevity, skin reaction, hair colour, body type, sweating), replacing ad-hoc LLM-based classification |
| Add payment stub after checkout | US-20 | ✅ Done | Checkout flow with payment stub and order confirmation implemented |
| Web shop should feel seamless from TMA | Feature: Seamless auth | ✅ Done | Telegram identity from TMA now propagates automatically to the web shop |

A formal Sprint Review to confirm this response with Mark directly could not be held
this Sprint — see [Sprint Review](#sprint-review) below for full details and the
resulting action plan.

---

## Delivered MVP v2

- Deterministic aroma type classification (Amplifier / Transformer / Refiner / Reactor)
  from 8 survey questions, LLM used only for explanation text generation
- Concrete, gender-filtered fragrance recommendations reusing existing catalogue
  matching logic
- "Matches your aroma type" markers on catalogue cards
- Aroma type persistence with a "Retake test" option
- Catalogue pagination (40 items/page, infinite scroll, navigation-persistent state)
- Checkout with payment stub (US-20)
- Redesigned home screen centred on the aroma type value proposition
- Telegram bot welcome flow with generated logo and WebApp deep-link buttons

Full detail: [CHANGELOG.md `[2.0.0]`](../../CHANGELOG.md#200--2026-07-05)

---

## Development Process

[docs/development-process.md](../../docs/development-process.md) — describes the
team's git workflow, branch naming, MR/review process, and configuration management,
including a Mermaid gitGraph diagram of actual Sprint activity.

---

## Architecture

- **Index:** [docs/architecture/README.md](../../docs/architecture/README.md)
- **Static view (components):** [docs/architecture/static-view/](../../docs/architecture/static-view/)
- **Dynamic view (sequence):** [docs/architecture/dynamic-view/](../../docs/architecture/dynamic-view/) — split into the current aroma-type flow and the retitled legacy recommendation flow
- **Deployment view:** [docs/architecture/deployment-view/](../../docs/architecture/deployment-view/)
- **ADR index:** [docs/architecture/adr/](../../docs/architecture/adr/) — 4 ADRs (backend framework, Telegram auth, LLM provider, JWT web auth)

### Summary

The static view shows the TMA and web shop frontends, the Go backend (transport →
usecase → infrastructure layers), PostgreSQL, and external dependencies (Telegram Bot
API, OpenRouter). The dynamic view documents two flows: the current deterministic
aroma-type flow (survey → scoring → LLM explanation → family/gender matching) and the
legacy LLM-classification flow retained for the original recommendation endpoint. The
deployment view documents the university VM hosting the backend, frontend, and
database, with a documented networking-configuration gap between dev and prod
 setups flagged as follow-up work.

---

## Quality Requirements and ADR Traceability

- [docs/quality-requirements.md](../../docs/quality-requirements.md) — 3 quality
  requirements (QR-01 performance, QR-02 availability, QR-03 security), each linked to
  the ADR(s) that address it
- [docs/quality-requirement-tests.md](../../docs/quality-requirement-tests.md) —
  automated QRT evidence

Removing the LLM from the aroma-type classification critical path (see
[ADR-003](../../docs/architecture/adr/0003-llm-provider.md)) directly improves the
system's standing against QR-02 (availability) by reducing dependency on third-party
LLM uptime for a core user flow.

---

## Testing and CI Status

- [docs/testing.md](../../docs/testing.md) — full testing strategy and coverage table
- [docs/definition-of-done.md](../../docs/definition-of-done.md) — updated with
  Assignment 5 architecture documentation requirements
- [docs/user-acceptance-tests.md](../../docs/user-acceptance-tests.md)

| Module | Coverage | Status |
|--------|----------|--------|
| internal/infrastructure/auth | 85.0% | ✅ |
| internal/usecase | 61.1% | ✅ |
| internal/infrastructure/telegram | 38.6% | ✅ |
| internal/transport/http | 29.2% | ⚠️ documented exception, carried from A4 |
| aroma_scoring.go | covered | ✅ |
| perfume_families.go / gender filter | covered | ✅ |

- **CI pipeline:** [Pipeline #49511](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/pipelines/49511)
- **Latest protected-branch run:** commit `c71b1915`

| CI job | Status |
|--------|--------|
| build | ✅ |
| unit-tests | ✅ |
| frontend-tests | ✅ |
| go-tests | ✅ |
| go-staticcheck | ✅ |
| lychee-check | ✅ |
| pages | ✅ |

All Assignment 4 gates remain active and unchanged; no gate was relaxed or removed
this Sprint.

### Screenshots

![Sprint milestone](./images/sprint-milestone.png)
![CI pipeline](./images/ci-pipline.png)
![Release v2.0.0](./images/release-v2.0.0.png)
![Example reviewed PR](./images/pr-example.png)
![Sprint Backlog board](./images/board-view.png)
![Hosted documentation site](./images/hosted-docs.png)

---

## Release and Changelog

- **SemVer release:** [v2.0.0](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/releases/v2.0.0)
- **Changelog:** [CHANGELOG.md](../../CHANGELOG.md)

---

## Product Access

| Artifact | Link |
|----------|------|
| Telegram bot | [@aromatype_bot](https://t.me/aromatype_bot) |
| Web shop | http://10.93.26.174 |
| Run/access instructions | [Root README.md](../../README.md) |
| Public demo video | [Watch demo](https://drive.google.com/file/d/1gkwB7awBUcK74zqwBhPsmapulmaSOMbY/view?usp=sharing) |

---

## UAT Results

A formal customer-executed UAT session could not be held this Sprint — see
[Sprint Review](#sprint-review) below. All 5 active scenarios (UAT-01–05, including the
2 new Assignment 5 scenarios for aroma-type methodology and checkout) were
**team-verified** ahead of the intended session and are pending customer confirmation.

| Scenario | Result (team-verified) |
|----------|------------------------|
| UAT-01: TMA survey → recommendations → in-app Buy | ✅ Pass |
| UAT-02: Search → cart with seamless auth | ✅ Pass |
| UAT-03: Cart session management | ✅ Pass |
| UAT-04: New aroma type methodology (new) | ✅ Pass |
| UAT-05: Checkout with payment stub (new) | ✅ Pass |

Full detail: [docs/user-acceptance-tests.md](../../docs/user-acceptance-tests.md)

---

## Sprint Review

A formal Sprint Review with the customer (Mark, @pavorkmert) could not be conducted
this Sprint — he was unavailable during the proposed window. This is the second
consecutive Sprint this has occurred; it is treated as a process risk and addressed
directly in the retrospective, not as an isolated incident.

No recording, transcript, or customer-executed UAT exists for this reporting period as
a result. Full details, the planned agenda, and action points:
[sprint-review-summary.md](./sprint-review-summary.md)

---

## Hosted Documentation Site

http://aromatype-86047c.pages.pg.innopolis.university

Exposes all maintained documentation (architecture, ADRs, roadmap, Definition of Done,
quality requirements, testing, UAT) as browsable, navigable pages.

---

## Contribution Traceability

| Team member | Sprint 3 focus | Issues created | MRs | Reviews |
|---|---|---|---|---|
| Nikita Ionov (@n.ionov) | Sprint planning, aroma scoring engine, architecture docs coordination, CI/hosted docs | 17 | 2 | ≥1 |
| Danil Lebedev (@dan.lebedev) | Aroma type UI, catalogue pagination/scroll fix, home screen redesign | 0 | 2 | ≥1 |
| Polina Iakovleva (@p.iakovleva) | LLM explainer, gender filtering, checkout backend, UI fixes | 3 | 7 | ≥1 |
| Matvey Gerasimov (@m.gerasimov) | Aroma type tests, ADRs, dynamic view diagram | 0 | 1 | ≥1 |
| Madina Valetova (@m.valetova) | Sprint Review docs, retrospective, reflection | 0 | 0 | ≥1 |

---

## Product Status and Next Steps

**Current status:** MVP v2 delivered and deployed. Aroma Type System v2 replaces the
previous ad-hoc classification with a deterministic, research-based engine. Full
architecture documentation and 4 ADRs are in place and hosted publicly. All Assignment
4 quality gates remain active and are extended with new tests for this Sprint's scope.

**Next steps (Sprint 4):**
- Reschedule and hold the Sprint Review with customer-executed UAT for all 5 scenarios
- Obtain explicit customer approval of MVP v2 and the new aroma-type methodology
- Close the `internal/transport/http` coverage gap (29.2% → 30%+)
- Reconcile dev/prod `docker-compose` networking configuration
- Begin MVP v3 planning (real payment integration, order/recommendation history)

---

## Report Documents

| Document | Link |
|----------|------|
| Sprint Review Summary | [sprint-review-summary.md](./sprint-review-summary.md) |
| Reflection | [reflection.md](./reflection.md) |
| Retrospective | [retrospective.md](./retrospective.md) |
| LLM report | [llm-report.md](./llm-report.md) |
| Roadmap | [docs/roadmap.md](../../docs/roadmap.md) |
| Definition of Done | [docs/definition-of-done.md](../../docs/definition-of-done.md) |
| Process Requirements | [Process_Requirements.md](https://gitlab.pg.innopolis.university/swp_26/swp_26/-/blob/main/Process_Requirements.md) |