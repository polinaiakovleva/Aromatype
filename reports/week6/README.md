# AromaType — Week 6 Report

**Project:** AromaType — AI-powered personalised fragrance recommendations (Telegram Mini App + Web Shop)
**License:** [MIT](../../LICENSE)

This is the canonical public Week 6 report for Assignment 6, Sprint 4.

> **Status note:** this report is being drafted during Sprint 4, ahead of the Week 6
> transition-readiness meeting and Sprint Review. Items that depend on that meeting
> (customer-facing documentation review outcome, customer feedback, Sprint Review,
> retrospective, reflection, LLM report, and the tagged trial release) are marked
> **Pending** below rather than filled in speculatively. This file will be updated in
> place as those happen, consistent with how earlier weekly reports in this repository
> have handled Sprint Reviews that could not yet be held.

---

## Table of contents

- [Sprint Overview](#sprint-overview)
- [Week 6 Trial-Release Changes](#week-6-trial-release-changes)
- [Product Access](#product-access)
- [Documentation](#documentation)
- [Customer-Facing Documentation Review](#customer-facing-documentation-review)
- [Transition Readiness](#transition-readiness)
- [Customer Feedback Response](#customer-feedback-response)
- [Quality, Testing, and CI Status](#quality-testing-and-ci-status)
- [Release and Changelog](#release-and-changelog)
- [UAT Results](#uat-results)
- [Sprint Review](#sprint-review)
- [Contribution Traceability](#contribution-traceability)
- [Product Status and Next Steps](#product-status-and-next-steps)
- [Report Documents](#report-documents)

---

## Sprint Overview

- **Sprint milestone:** [Sprint 4](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/4)
- **Sprint dates:** 6 July 2026 — 12 July 2026
- **Sprint Goal:** Deliver a stable, customer-triable Week 6 release of the
  checkout/payment flow (US-20): working mock and YooKassa (test-mode) payment
  providers, cart clearing on order placement, and critical Telegram WebView routing
  fixes discovered during real-device testing — so the customer can independently run
  a full browse → checkout → pay → view-order cycle and give transition-readiness
  feedback. Alongside this, raise `internal/transport/http` test coverage to close a
  known Assignment 4 gap, and fix a correctness regression in LLM fallback
  explanations.
- **Total Sprint 4 size in Story Points:** see the [Sprint 4 milestone](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/4)
  for the authoritative per-issue Story Point breakdown (not re-summed here to avoid
  drift from the tracked source of truth). At time of writing, 5/5 milestone work items
  are closed.
- **Product Backlog board:** [View board](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards)
- **Sprint 4 Backlog board:** [Sprint 4](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards?milestone_title=Sprint+4)

---

## Week 6 Trial-Release Changes

Full detail: [CHANGELOG.md `[Unreleased]`](../../CHANGELOG.md#unreleased)

- Real YooKassa payment integration (test mode) behind `POST /api/web/orders/:id/pay`,
  confirmed via webhook re-fetch rather than trusting the notification body ([ADR-005](../../docs/architecture/adr/0005-yookassa-payment-provider.md))
- Mock payment provider (`PAYMENT_PROVIDER=mock`, default) simulating the full checkout
  flow without a registered merchant account, for demo and testing
- Cart automatically clears after a successful order
- Fixed a Telegram WebView routing regression that misrouted users into the TMA survey
  tree after returning from a payment redirect
- Fixed a navigation-state race (`useStickyShopModeMarker`) that could leave the
  survey-completion or checkout flow stuck on a permanent loading screen inside
  Telegram WebView — root-caused to a single source and covered by a new regression
  test (`routing-scenarios.test.tsx`)
- Fixed LLM fallback explanations always rendering in Russian, with Latin-script drift
  now detected and retried instead of shown to the user
- `internal/transport/http` test coverage raised from 23.9% to 53.4%, closing a gap
  carried over from Assignment 4 (see [docs/testing.md](../../docs/testing.md))

---

## Product Access

| Artifact | Link |
|----------|------|
| Telegram bot | [@aromatype_bot](https://t.me/aromatype_bot) |
| Web shop | http://10.93.26.174 |
| Run/access instructions | [Root README.md](../../README.md) |
| Week 6 SemVer trial release | **Pending** — not yet tagged at time of writing; see [Product Status and Next Steps](#product-status-and-next-steps) |

---

## Documentation

| Document | Link |
|----------|------|
| Root README (product overview, access, setup) | [README.md](../../README.md) |
| Contributor workflow | [CONTRIBUTING.md](../../CONTRIBUTING.md) |
| AI agent instructions | [AGENTS.md](../../AGENTS.md) |
| Customer handover (access, secrets, transition status) | [docs/customer-handover.md](../../docs/customer-handover.md) |
| Hosted documentation site | http://aromatype-86047c.pages.pg.innopolis.university |
| Roadmap | [docs/roadmap.md](../../docs/roadmap.md) |

`README.md`, `CONTRIBUTING.md` (new this Sprint), and `AGENTS.md` were rewritten this
Sprint to reflect the actual current product surface — the previous versions predated
the web-shop order/payment flow and aroma-type system and no longer described them.
`docs/roadmap.md` has not yet been updated for Sprint 4/5 — tracked as a Week 7 item.

---

## Customer-Facing Documentation Review

**Pending** — scheduled for the Week 6 transition-readiness meeting. In preparation,
the team refreshed `README.md`, `AGENTS.md`, created `CONTRIBUTING.md`, and rewrote
`docs/customer-handover.md` to make the current access, secrets, and transition scope
concretely inspectable ahead of that review, rather than asking the customer to review
stale documentation. The review outcome (what the customer found clear, unclear, or
missing) will be recorded here after the meeting.

---

## Transition Readiness

Per [docs/customer-handover.md](../../docs/customer-handover.md), the preliminary
assessment ahead of the Week 6 meeting:

- **Handover level (preliminary):** Ready for independent use — pending customer
  confirmation. The product is deployed and functional end to end (survey → aroma
  type → catalogue → cart → checkout → pay → order status), but the customer has not
  yet independently deployed, operated, or used it.
- **Customer-confirmation status:** Not yet accepted — awaiting the Week 6 meeting.
- **What must happen in Week 7:** hold the transition-readiness meeting and customer
  trial (this Sprint's outcome feeds directly into it), tag and deploy the Week 6
  trial release, close the documentation-currency gap on `docs/roadmap.md`, and
  address whatever follow-up items the customer raises during the trial.

Known limitations going into the meeting (also listed in `docs/customer-handover.md`):
no automated database backups, real payments require the customer's own YooKassa
merchant account, schema migrations require manual intervention, and the team remains
the sole operator of the production server and third-party credentials (LLM,
Telegram bot, admin token).

---

## Customer Feedback Response

| Feedback point | Resulting work | Status |
|---|---|---|
| Replace the checkout payment stub with a real payment provider (raised earlier re: MVP v3 planning, tracked in `docs/roadmap.md`) | YooKassa (test mode) + mock provider integration | ✅ Done this Sprint |

New feedback from the Week 6 trial and transition-readiness meeting is **pending** and
will be added to this table after the meeting, per the process used in prior weekly
reports when a review had not yet occurred.

---

## Quality, Testing, and CI Status

- [docs/testing.md](../../docs/testing.md) — full testing strategy and coverage table
  (updated this Sprint)
- [docs/quality-requirements.md](../../docs/quality-requirements.md) — QR-01–03, all
  still enforced; ADR-005 traceability added for QR-03 (payment webhook verification)
- [docs/quality-requirement-tests.md](../../docs/quality-requirement-tests.md)

| Module | Coverage | Status |
|--------|----------|--------|
| internal/infrastructure/auth | 85.0% | ✅ |
| internal/usecase | 53.9% | ✅ |
| internal/infrastructure/telegram | 31.1% | ✅ (closer to threshold than before — flagged as follow-up) |
| internal/transport/http | 53.4% | ✅ closed this Sprint (was 23.9%) |
| internal/infrastructure/payment | 78.2% | ✅ new module this Sprint |

No Assignment 4 QRT threshold was lowered or skipped this Sprint.

### Screenshots

**Pending** — Sprint milestone, CI pipeline, release, and example reviewed MR
screenshots will be added to `reports/week6/images/` before submission.

---

## Release and Changelog

- **SemVer release:** **Pending** — the Week 6 trial release has not yet been tagged.
  This is the most important open item before Week 6 submission (see
  [Product Status and Next Steps](#product-status-and-next-steps)).
- **Changelog:** [CHANGELOG.md](../../CHANGELOG.md) — `[Unreleased]` section is current
  as of this report.

---

## UAT Results

Active scenarios: [docs/user-acceptance-tests.md](../../docs/user-acceptance-tests.md).
UAT-05 ("Complete checkout with the payment stub") is now stale in description — it
predates real payment integration and needs its steps updated to reflect the actual
mock/YooKassa pay flow before it can be re-run as written. This is tracked as a
Week 6/7 follow-up, not silently left inconsistent.

| Scenario | Result |
|----------|--------|
| UAT-01–04 | Not re-run this Sprint; last verified in Week 5 |
| UAT-05: Checkout with payment | **Pending update** — scenario text describes the old stub, needs rewriting against the real pay flow before execution |

Customer-executed UAT for the Week 6 trial is **pending** the transition-readiness
meeting.

---

## Sprint Review

**Pending** — not yet held at time of writing. Will be conducted following the Sprint
4 Goal, this Sprint's trial release, and the transition-readiness meeting, per
[Process Requirements](https://gitlab.pg.innopolis.university/swp_26/swp_26/-/blob/main/Process_Requirements.md).
Summary will be recorded in `reports/week6/sprint-review-summary.md` once held.

---

## Contribution Traceability

Based on `git log` authorship on `main` for the Sprint 4 date range (6–12 July 2026);
per-person issue/MR/review breakdown from GitLab is **pending** confirmation from each
team member, since it isn't fully reconstructable from commit authorship alone.

| Team member | Commits (this range) | Sprint 4 focus (from commit history) |
|---|---|---|
| Nikita Ionov (@n.ionov) | 13 | *(pending self-report — not fully inferable from commit subjects alone)* |
| Polina Iakovleva (@p.iakovleva) | 2 (+2 under a differently-cased local git identity) | Payment provider integration groundwork, `internal/transport/http` test coverage, documentation (README, AGENTS.md, CONTRIBUTING.md, customer-handover.md, testing.md) |

Danil Lebedev, Matvey Gerasimov, and Madina Valetova have no commits on `main` in this
date range under their known GitLab handles — their Sprint 4 contribution (if any, e.g.
review, non-code work) is **pending** self-report for this table.

---

## Product Status and Next Steps

**Current status:** Sprint 4 milestone shows 5/5 work items closed. The checkout/pay
flow is functionally complete and deployed with both mock and real (test-mode)
payment providers. Critical Telegram WebView routing bugs found during real-device
testing this Sprint are fixed and regression-tested. `internal/transport/http` test
coverage gap from Assignment 4 is closed.

**Most important open item:** no Week 6 SemVer release has been tagged yet. Per
Assignment 6 Part 2, this must point to a commit on `main`, be tagged `vX.Y.Z`, and
link to this report, the Sprint 4 milestone, and `docs/customer-handover.md`.

**Next steps (Sprint 5 / Week 7):**
- Tag and deploy the Week 6 trial release
- Hold the Week 6 transition-readiness meeting and customer trial; record outcome here
  and convert findings into Sprint 5 PBIs
- Hold the Week 6 Sprint Review, retrospective, and write the reflection and LLM usage
  report (`reports/week6/sprint-review-summary.md`, `retrospective.md`, `reflection.md`,
  `llm-report.md`)
- Update `docs/roadmap.md` for Sprint 4/5 and MVP v3
- Rewrite UAT-05 to match the real payment flow
- Follow up on the `internal/infrastructure/telegram` coverage regression (38.6% → 31.1%)

---

## Report Documents

| Document | Link |
|----------|------|
| Sprint Review Summary | **Pending** — `reports/week6/sprint-review-summary.md` not yet written |
| Reflection | **Pending** — `reports/week6/reflection.md` not yet written |
| Retrospective | **Pending** — `reports/week6/retrospective.md` not yet written |
| LLM report | **Pending** — `reports/week6/llm-report.md` not yet written |
| Roadmap | [docs/roadmap.md](../../docs/roadmap.md) |
| Definition of Done | [docs/definition-of-done.md](../../docs/definition-of-done.md) |
| Process Requirements | [Process_Requirements.md](https://gitlab.pg.innopolis.university/swp_26/swp_26/-/blob/main/Process_Requirements.md) |
