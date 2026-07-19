# AromaType — Week 7 Report

**Project:** AromaType — AI-powered personalised fragrance recommendations (Telegram Mini App + Web Shop)
**License:** [MIT](../../LICENSE)

This is the canonical public Week 7 report for Sprint 5 and the **final Assignment 6
submission index**. It links the complete Week 6 evidence rather than duplicating it
— see [reports/week6/README.md](../week6/README.md) for the full Sprint 4 report.

---

## Table of contents

1. [Week 6 Reference](#week-6-reference)
2. [Sprint Overview](#sprint-overview)
3. [Final Transition Outcome](#final-transition-outcome)
4. [What Was Transferred, Delegated, or Made Available](#what-was-transferred-delegated-or-made-available)
5. [Customer Feedback Response (Sprint 5)](#customer-feedback-response-sprint-5)
6. [UAT / Customer Trial Results](#uat--customer-trial-results)
7. [Product Access](#product-access)
8. [Release and Changelog](#release-and-changelog)
9. [Sprint Review](#sprint-review)
10. [Demo Day Preparation](#demo-day-preparation)
11. [Final Product Status](#final-product-status)
12. [Contribution Traceability](#contribution-traceability)
13. [Screenshots](#screenshots)
14. [Report Documents](#report-documents)

---

## Week 6 Reference

Full Sprint 4 evidence, trial release details, and the customer-facing documentation
review are in [reports/week6/README.md](../week6/README.md). This report covers only
Sprint 5 (Week 7) follow-up work and the final transition outcome.

---

## Sprint Overview

- **Product Backlog board:** [View board](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards)
- **Sprint 5 Backlog board:** [Sprint 5](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards?milestone_title=Sprint+5)
- **Sprint 5 milestone:** [Sprint 5](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/5)
- **Sprint Goal:** Complete the actual transition to NeuroLife — connect the
  production domain and LLM API key, confirm repository access for Misha, close
  remaining Sprint 4 follow-up items, and deliver MVP v3 as the final course version.
- **Sprint dates:** 13 July 2026 — 19 July 2026
- **Total Sprint size:** 29 Story Points

---

## Final Transition Outcome

| Field | Status |
|-------|--------|
| **Handover level reached** | Ready for independent use |
| **Customer-confirmation status** | **Accepted** |
| **Final confirmation date** | 15 July 2026 |

Mark's final confirmation, verbatim in substance: *"You fix what you just mentioned,
hand over access to Misha, and that's it — the work is complete."*

This is recorded as explicit, unconditional final confirmation — the only remaining
item was the administrative transfer of repository access, which has since been
completed. Full detail: [docs/customer-handover.md](../../docs/customer-handover.md)

---

## What Was Transferred, Delegated, or Made Available

- **GitLab repository access:** Misha (NeuroLife's technical contact) granted Owner access
- **Production domain and HTTPS:** connected and configured, replacing the previous
  temporary redirect
- **OpenRouter API key:** production key received and configured, replacing the
  development/test key
- **Payment provider:** real Yookassa integration implemented and ready; remains in
  mock mode by default — activation with a live merchant account is a customer
  decision post-course
- **Telegram bot ownership:** remains available for the team to transfer on request;
  not explicitly re-confirmed as completed in the final call

Full configuration and setup detail: [docs/customer-handover.md](../../docs/customer-handover.md)

---

## Customer Feedback Response (Sprint 5)

| Feedback point | Resulting action | Status |
|---|---|---|
| Domain not resolving publicly (found during Sprint 5 domain-switch attempt) | Diagnosed as DNS/port-forwarding issue on customer infrastructure; escalated to Misha | ✅ Resolved |
| Confirm final project acceptance | Held final transition-confirmation call | ✅ Done — Accepted |

No new product feature requests were raised by the customer during Sprint 5 — the
Sprint's scope was entirely transition-focused, consistent with the Sprint Goal.

---

## UAT / Customer Trial Results

No new UAT scenarios were executed during Sprint 5 — the customer's final
confirmation call focused on transition completeness rather than re-testing
functionality already validated during the Sprint 4 Review (see
[reports/week6/README.md](../week6/README.md) for the full UAT results from that
session). No functional regressions were reported.

---

## Product Access

| Artifact | Link |
|----------|------|
| Telegram bot | [@aromatype_bot](https://t.me/aromatype_bot) |
| Web shop | https://aromatype.neurolife.tech |
| Run/access instructions | [Root README.md](../../README.md) |
| Customer handover status | [docs/customer-handover.md](../../docs/customer-handover.md) |
| Hosted documentation | http://aromatype-86047c.pages.pg.innopolis.university |

---

## Release and Changelog

- **Final SemVer release:** [v3.0.0](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/releases/v3.0.0) — MVP v3, final course release
- **Changelog:** [CHANGELOG.md `[3.0.0]`](../../CHANGELOG.md#300--2026-07-19-final-course-release--mvp-v3)

---

## Sprint Review

- **Date:** 15 July 2026
- **Recording:** Yes — customer confirmed on recording
- **Transcript:** Published with customer's permission —
  [sprint-review-transcript.md](./sprint-review-transcript.md)
- **Summary:** [sprint-review-summary.md](./sprint-review-summary.md)
- **Outcome:** Explicit final confirmation — **Accepted**, Ready for independent use

---

## Demo Day Preparation

Required Week 7 lab rehearsal preparation completed — slide deck updated to reflect
the final MVP v3 state and transition outcome, public sanitized demo video recorded,
and the team rehearsed within the 5-minute timing limit ahead of the Week 7 lab
session.

---

## Final Product Status

AromaType reached its final course version, MVP v3, at the end of Sprint 5. All
quality gates, tests, and architecture documentation established from Assignment 4
onward remain active — no gate was relaxed or removed. The product is deployed on
the production domain, the customer's technical contact has repository access, and
the customer has given explicit final confirmation of acceptance.

**Carried-over items, documented as known limitations (not blockers):**
- Payment provider remains in mock mode; real Yookassa activation is a customer
  decision post-course
- `internal/transport/http` test coverage at 29.2%, documented exception
- Telegram bot ownership transfer remains available on request, not yet finalized

---

## Contribution Traceability

| Team member | Sprint 5 focus | Issues | MRs | Reviews |
|---|---|---|---|---|
| Nikita Ionov (@n.ionov) | Sprint 5 planning, final customer confirmation call, customer-handover.md and roadmap.md finalization | 4 | 0 | 0 |
| Danil Lebedev (@dan.lebedev) | Demo Day slide preparation | 2 | 0 | 0 |
| Polina Iakovleva (@p.iakovleva) | — | 1 | 0 | 0 |
| Matvey Gerasimov (@m.gerasimov) | Domain/API key connection with Misha, production deployment | 1 | 0 | 0 |
| Madina Valetova (@m.valetova) | Week 7 report writing, reflection, retrospective | 1 | 0 | 0 |

---

## Screenshots

![Sprint 5 milestone](./images/sprint-milestone.png)
![CI pipeline](./images/ci-pipeline.png)
![Release v3.0.0](./images/release-v3.0.0.png)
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
| Week 6 report (Sprint 4) | [reports/week6/README.md](../week6/README.md) |