# AromaType — Week 4 Report

**Project:** AromaType — AI-powered personalised fragrance recommendations (Telegram Mini App + Web Shop)
**License:** [MIT](../../LICENSE)

This is the canonical public Week 4 report and submission index for Assignment 4.

---

## Table of contents

1. [Sprint Overview](#sprint-overview)
2. [Customer Feedback Response](#customer-feedback-response)
3. [Quality and Testing](#quality-and-testing)
4. [CI and Automation](#ci-and-automation)
5. [UAT Results](#uat-results)
6. [Release and Changelog](#release-and-changelog)
7. [MVP v1 Access](#mvp-v1-access)
8. [Customer Review](#customer-review)
9. [Contribution Traceability](#contribution-traceability)
10. [Product Status and Next Steps](#product-status-and-next-steps)
11. [Report Documents](#report-documents)

---

## Sprint Overview

- **Sprint milestone:** [Sprint 2](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/2)
- **Sprint Goal:** Improve product quality and reliability — add automated tests and CI quality gates, address customer feedback from Sprint 1 Review (seamless TMA auth, web shop inside TMA, cart bug fix, UI fixes), and deliver the checkout stub.
- **Sprint dates:** 22 June 2026 — 28 June 2026
- **Total Sprint size:** 38 Story Points
- **Product Backlog board:** [View board](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards)
- **Sprint Backlog board:** [View Sprint 2](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards?milestone_title=Sprint+2)

### Delivered product changes

- Seamless TMA → web shop authentication: Telegram identity from initData is automatically propagated to the web shop — no second login required
- Removed duplicate "Retake survey" button in TMA results screen
- Removed grey "Go to Shop" button that did not match design system
- Removed mismatched blue button from TMA
- Automated unit tests for backend critical modules (auth: 85%, usecase: 61.1%, telegram: 38.6%, transport/http: 29.2%)
- Automated integration tests for API latency, health endpoint, and auth enforcement
- Go staticcheck added as additional CI QA check
- All CI jobs passing on protected default branch

---

## Customer Feedback Response

Feedback received during Sprint 1 Review + UAT session with Mark (@pavorkmert) on 25 June 2026.

| Feedback point | Resulting PBI | Status | Response |
|---|---|---|---|
| Seamless auth: TMA identity should auto-login to web shop | Feature issue | ✅ Done | Implemented in Sprint 2 — TMA initData propagated to web shop |
| Duplicate "Retake survey" button in TMA | UI fix issue | ✅ Done | Removed duplicate button |
| Grey "Go to Shop" button doesn't match design | UI fix issue | ✅ Done | Button removed |
| Mismatched blue button doesn't fit palette | UI fix issue | ✅ Done | Button removed |
| Web shop should open inside TMA, not external browser | Feature issue | ✅ Done | Implemented in Sprint 2 |
| Bug: cart persists after logout | Bug issue | 🔄 In Progress | Fix in progress — depends on seamless auth being stable |
| Swap cart/favourites placement in navigation | UI fix issue | ✅ Done | Cart moved to main nav, favourites to profile |
| Add payment stub after checkout | US-20 | 📋 Planned | Deferred to Sprint 3 — quality work took priority |
| Survey methodology needs scientific grounding | Research PBI | 📋 Planned | Mark will send reference bot; research deferred to Sprint 3 |
| Add fragrance bottle images to TMA cards | Enhancement | 📋 Planned | Deferred to Sprint 3 |

---

## Quality and Testing

- **Quality requirements:** [docs/quality-requirements.md](../../docs/quality-requirements.md)
- **Quality requirement tests:** [docs/quality-requirement-tests.md](../../docs/quality-requirement-tests.md)
- **Testing strategy:** [docs/testing.md](../../docs/testing.md)
- **Definition of Done:** [docs/definition-of-done.md](../../docs/definition-of-done.md)

### Quality model

Three quality requirements using distinct ISO/IEC 25010 sub-characteristics:

| ID | Sub-characteristic | Threshold |
|----|-------------------|-----------|
| QR-01 | Performance efficiency — Time behaviour | p95 ≤ 200ms per endpoint |
| QR-02 | Reliability — Availability | Health endpoint returns HTTP 200 within 1s |
| QR-03 | Security — Confidentiality | Protected routes return HTTP 401 with no resource data |

### Testing status

| Module | Coverage | Status |
|--------|----------|--------|
| internal/infrastructure/auth | 85.0% | ✅ |
| internal/usecase | 61.1% | ✅ |
| internal/infrastructure/telegram | 38.6% | ✅ |
| internal/transport/http | 29.2% | ⚠️ marginally below 30% — planned fix Sprint 3 |

**Unit tests:** `backend/internal/**/*_test.go` · `frontend/src/**/*.test.tsx`

**Integration tests:** `backend/integration/*_test.go`

**Automated QRTs:** `backend/integration/latency_test.go`, `backend/integration/health_test.go`, `backend/integration/web_*_test.go`

---

## CI and Automation

- **Latest CI pipeline (protected main branch):** [Pipeline #48135](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/pipelines/48135)
- **Branch protection:** [Settings → Repository → Protected branches](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/settings/repository)

| Job | Status |
|-----|--------|
| build | ✅ |
| unit-tests | ✅ |
| frontend-tests | ✅ |
| go-tests | ✅ |
| go-staticcheck | ✅ |
| lychee-check | ✅ |

**Additional QA check:** `go-staticcheck` — static analysis catching unused code,
incorrect API usage, and deprecated functions. Runs on every push to main.

All CI jobs, coverage thresholds, and QRTs established in Assignment 4 are maintained
project assets. Later Sprints must keep them passing or replace with equivalent or
stronger coverage when the product changes.

### Screenshots

![Sprint milestone](./images/sprint-milestone.png)
![CI pipeline](./images/ci-pipeline.png)
![Branch protection](./images/branch-protection.png)
![Coverage report](./images/coverage-report.png)
![QA check result](./images/qa-check.png)
![SemVer release](./images/release-v1.1.0.png)
![Example reviewed PR](./images/pr-example.png)

---

## UAT Results

UAT conducted with Mark (@pavorkmert) during Sprint Review on 25 June 2026.

| Scenario | Result | Notes |
|----------|--------|-------|
| UAT-01: TMA survey → recommendations → Buy → web shop | ✅ Pass | End-to-end flow works |
| UAT-02: Search → product page → add to cart | ⚠️ Pass with issues | Search works; UI issues found and fixed in Sprint 2 |
| UAT-03: Authenticate → cart → remove item | ❌ Fail | Bug: cart persists after logout — fix in progress |

Full UAT documentation: [docs/user-acceptance-tests.md](../../docs/user-acceptance-tests.md)

---

## Release and Changelog

- **SemVer release:** [v1.1.0](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/releases/v1.1.0)
- **Changelog:** [CHANGELOG.md](../../CHANGELOG.md)

---

## MVP v1 Access

| Artifact | Link |
|----------|------|
| Telegram bot | [@aromatype_bot](https://t.me/aromatype_bot) |
| Web shop | http://10.93.26.174 |
| Run instructions | [Root README.md](../../README.md) |
| Public demo video | [Watch demo](https://drive.google.com/file/d/1pWx8u-tO4l1PUBX8QzRi9AsBzdfaXGis/view?usp=sharing) |

---

## Customer Review

- **Transcript:** [customer-review-transcript.md](./customer-review-transcript.md)
- **Summary:** [customer-review-summary.md](./customer-review-summary.md)

---

## Contribution Traceability

| Team member | Sprint 2 issues | PRs/MRs | Reviews | Focus area |
|---|---|---|---|---|
| Nikita Ionov (@n.ionov) | Backlog, docs, CI config | 0 | 5 | CI setup, documentation, coordination |
| Danil Lebedev (@dan.lebedev) | UI fixes | 3 (!23, !28, !29) | 1 | TMA UI fixes, web shop inside TMA |
| Polina Iakovleva (@p.iakovleva) | Seamless auth, cart bug | 3 (!22, !24, !27) | 1 | Backend auth propagation, integration tests |
| Matvey Gerasimov (@m.gerasimov) | Backend tests | 1 (!25) | 1 | Unit tests, QRT implementation |
| Madina Valetova (@m.valetova) | Reporting | 0 | 0 | Customer review docs, retrospective |

---

## Product Status and Next Steps

**Current status:** TMA and web shop are live and integrated. All Sprint 2 UI fixes
delivered. Seamless auth working. Automated tests and CI quality gates in place.

**Next steps (Sprint 3):**
- Fix cart/logout bug
- Implement checkout payment stub (US-20)
- Research and redesign survey methodology based on Mark's reference
- Bring `internal/transport/http` coverage above 30%

See [docs/roadmap.md](../../docs/roadmap.md) for full roadmap.

---

## Report Documents

| Document | Link |
|----------|------|
| Reflection | [reflection.md](./reflection.md) |
| Retrospective | [retrospective.md](./retrospective.md) |
| LLM report | [llm-report.md](./llm-report.md) |
| Roadmap | [docs/roadmap.md](../../docs/roadmap.md) |
| Definition of Done | [docs/definition-of-done.md](../../docs/definition-of-done.md) |
| Quality requirements | [docs/quality-requirements.md](../../docs/quality-requirements.md) |
| Quality requirement tests | [docs/quality-requirement-tests.md](../../docs/quality-requirement-tests.md) |
| Testing | [docs/testing.md](../../docs/testing.md) |
| User acceptance tests | [docs/user-acceptance-tests.md](../../docs/user-acceptance-tests.md) |
| Process Requirements | [Process_Requirements.md](https://gitlab.pg.innopolis.university/swp_26/swp_26/-/blob/main/Process_Requirements.md) |