# AromaType — Week 6 Report

**Project:** AromaType — AI-powered personalised fragrance recommendations (Telegram Mini App + Web Shop)
**License:** [MIT](../../LICENSE)

This is the canonical public Week 6 report for Sprint 4 (Assignment 6).

---

## Table of contents

- [AromaType — Week 6 Report](#aromatype--week-6-report)
  - [Table of contents](#table-of-contents)
  - [Sprint Overview](#sprint-overview)
  - [Trial Release Summary](#trial-release-summary)
  - [Product Access](#product-access)
  - [Customer-Facing Documentation Review](#customer-facing-documentation-review)
  - [Transition-Readiness Summary](#transition-readiness-summary)
  - [Customer Feedback Response](#customer-feedback-response)
  - [Quality, Testing, and Architecture Updates](#quality-testing-and-architecture-updates)
  - [UAT / Customer Trial Results](#uat--customer-trial-results)
  - [Release and Changelog](#release-and-changelog)
  - [Sprint Review](#sprint-review)
  - [Product Status and Week 7 Follow-Up](#product-status-and-week-7-follow-up)
  - [Contribution Traceability](#contribution-traceability)
  - [Screenshots](#screenshots)
  - [Report Documents](#report-documents)

---

## Sprint Overview

- **Product Backlog board:** [View board](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards)
- **Sprint 4 Backlog board:** [Sprint 4](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards?milestone_title=Sprint+4)
- **Sprint 4 milestone:** [Sprint 4](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/4)
- **Sprint Goal:** Deliver a stable trial/handover-candidate release, review the
  customer-facing documentation set with Mark, and respond to Sprint 3 Review
  feedback (checkout input validation, search).
- **Sprint dates:** 6 July 2026 — 12 July 2026
- **Total Sprint size:** ≈51 Story Points

---

## Trial Release Summary

Sprint 4 delivered the following as the Week 6 trial/handover-candidate release:

- Real YooKassa payment integration (test mode) alongside the existing mock provider
- Fixes for the TMA/shop navigation misrouting and loading-hang bugs surfaced during
  the Sprint 3 → Sprint 4 transition period
- LLM fallback explanations corrected to Russian (previously regressed to English)
- Checkout form now highlights invalid phone/email/address fields inline
- Web shop scroll restored on Android and Telegram Desktop
- Cart automatically clears after an order is placed
- Increased backend HTTP handler test coverage
- Customer-facing documentation set created/expanded: `CONTRIBUTING.md`,
  `AGENTS.md`, `docs/customer-handover.md`, rewritten `README.md`

Full detail: [CHANGELOG.md `[2.1.0]`](../../CHANGELOG.md#210--2026-07-12-week-6-trial--handover-candidate-release)

---

## Product Access

| Artifact | Link |
|----------|------|
| Telegram bot | [@aromatype_bot](https://t.me/aromatype_bot) |
| Web shop | http://10.93.26.174 |
| Run/access instructions | [Root README.md](../../README.md) |
| CONTRIBUTING.md | [CONTRIBUTING.md](../../CONTRIBUTING.md) |
| AGENTS.md | [AGENTS.md](../../AGENTS.md) |
| Customer handover status | [docs/customer-handover.md](../../docs/customer-handover.md) |
| Hosted documentation | http://aromatype-86047c.pages.pg.innopolis.university |

---

## Customer-Facing Documentation Review

The team walked Mark through `docs/customer-handover.md` live during the Sprint 4
Review (10 July 2026). Key outcome: Mark confirmed the documentation covers what is
required for the course assignment, and — rather than requesting a repository
export — opted to have Misha (NeuroLife's technical contact) added directly as a
GitLab repository **Owner**. He asked whether the documentation should additionally
be reviewed by Misha for technical completeness; the team agreed this would happen
once Misha has access.

**What the customer found clear:** overall structure, what's needed for a course
handover.
**What required no further explanation:** the payment provider's mock/real dual
setup — Mark tested checkout and only raised a UX issue, not a concern about
payment authenticity.
**Not yet reviewed in technical depth:** environment variable/configuration details
— pending Misha's review once granted access.

---

## Transition-Readiness Summary

**What must still happen in Week 7:**
- Receive production domain and OpenRouter API key from Misha (requested, not yet
  received as of this report)
- Confirm Misha's repository Owner access has been granted
- Connect the production domain (Caddy config, `.env` updates, BotFather Mini App
  URL) once received
- Clarify Telegram bot ownership transfer (not yet discussed in concrete terms)
- Hold the final transition confirmation meeting (confirmed: Monday, Week 7, 11:00)

See [docs/customer-handover.md](../../docs/customer-handover.md) for the full
transition scope, what has been transferred/retained, and known limitations.

---

## Customer Feedback Response

| Feedback point | Resulting PBI | Status | Response |
|---|---|---|---|
| Checkout form accepted invalid email/phone without validation feedback | Bug/UX issue | ✅ Done | Inline validation now highlights invalid phone/email/address fields before submission |
| Search only matches name/brand, not scent notes/keywords | Feature request | ⏸️ Not planned | Explicitly deprioritised per Mark's own guidance ("lower priority") — not pursued this Sprint or planned for Sprint 5 |
| Why was the LLM model constrained to GPT-4o-mini specifically | Process feedback | ✅ Acknowledged | Team will request an unconstrained API key from Misha rather than specifying the mini variant |
| Cart could not be added to directly from the recommendation screen | Clarification | N/A | Confirmed as expected current behaviour (requires visiting the product page first), not a defect |

---

## Quality, Testing, and Architecture Updates

- Increased backend HTTP handler test coverage (`internal/transport/http`)
- No new architecture views or ADRs were required this Sprint — the payment
  integration follows the existing provider-interface pattern documented in ADR-005
- All Assignment 4/5 quality gates (CI checks, coverage thresholds, QRTs) remain
  active and unchanged
- Latest CI pipeline: [Pipeline #50750](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/pipelines/50750) — all jobs green,
  including `lychee-check` after extending its scope to `docs/**/*.md` (established
  in Assignment 5)

---

## UAT / Customer Trial Results

Mark explored the product independently during the Sprint 4 Review call rather than
following a scripted walkthrough — effectively exercising the core flows:

| Area | Result | Notes |
|------|--------|-------|
| Survey → aroma type result | ✅ Pass | Positive feedback on question design; correctly identified 2 of 4 types unprompted |
| Catalogue → product page → match marker | ✅ Pass | Confirmed marker visibility and per-type colour |
| Search | ⚠️ Pass with known limitation | Name/brand only — explicitly not being extended, see feedback table above |
| Checkout | ⚠️ Pass with issue (now fixed) | Order flow completed; missing validation feedback identified and fixed same Sprint |

Full UAT documentation: [docs/user-acceptance-tests.md](../../docs/user-acceptance-tests.md)

---

## Release and Changelog

- **SemVer release:** [v2.1.0](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/releases/v2.1.0) — Week 6 trial /
  handover-candidate release
- **Changelog:** [CHANGELOG.md](../../CHANGELOG.md)

---

## Sprint Review

- **Date:** 10 July 2026
- **Recording:** Yes — customer confirmed on recording
- **Transcript:** Published with customer's permission —
  [sprint-review-transcript.md](./sprint-review-transcript.md)
- **Summary:** [sprint-review-summary.md](./sprint-review-summary.md)
- **Outcome:** Positive but conditional — *"Make the fixes we discussed and we'll
  take another look... you've done solid work."* Recorded as **Accepted with
  follow-up items**. Next meeting confirmed for Monday, Week 7, 11:00.

---

## Product Status and Week 7 Follow-Up

**Current status:** The trial release is live and was reviewed directly by the
customer. Core flows (survey, aroma type, catalogue, checkout with real and mock
payment) all function correctly. Handover documentation is in place and reviewed by
the customer at a high level.

**Follow-up for Week 7:**
- Receive and configure production domain + OpenRouter API key
- Confirm Misha's repository access and have him review handover docs technically
- Clarify and complete Telegram bot ownership transfer
- Hold the final Week 7 transition-confirmation meeting and record the final
  handover level and customer-confirmation status

---

## Contribution Traceability

| Team member | Sprint 4 focus | Issues | MRs | Reviews |
|---|---|---|---|---|
| Nikita Ionov (@n.ionov) | Sprint 4 planning, customer-facing docs (handover, README, CONTRIBUTING, AGENTS), Sprint Review facilitation, CI fix | 1 | 1 | ≥1 |
| Danil Lebedev (@dan.lebedev) | Checkout validation UI, scroll fix (Android/Telegram Desktop) | 1 | 1 | ≥1 |
| Polina Iakovleva (@p.iakovleva) | YooKassa integration, mock payment provider, backend test coverage, issue authoring for Sprint 4 | 8 | 8 | ≥1 |
| Matvey Gerasimov (@m.gerasimov) | TMA/shop mode-persistence debugging, LLM regression fix | 2 | 1 | ≥1 |
| Madina Valetova (@m.valetova) | Sprint Review transcript/summary, reflection, retrospective | 0 | 1 | ≥1 |

---

## Screenshots

![Sprint 4 milestone](./images/sprint-milestone.png)
![CI pipeline](./images/ci-pipeline.png)
![Release v2.1.0](./images/release-v2.1.0.png)
![Example reviewed PR](./images/pr-example.png)

---

## Report Documents

| Document | Link |
|----------|------|
| Sprint Review transcript | [sprint-review-transcript.md](./sprint-review-transcript.md) |
| Sprint Review summary | [sprint-review-summary.md](./sprint-review-summary.md) |
| Reflection | [reflection.md](./reflection.md) |
| Retrospective | [retrospective.md](./retrospective.md) |
| LLM report | [llm-report.md](./llm-report.md) |
| Roadmap | [docs/roadmap.md](../../docs/roadmap.md) |
| Customer handover | [docs/customer-handover.md](../../docs/customer-handover.md) |