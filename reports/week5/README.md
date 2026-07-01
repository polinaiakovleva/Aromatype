# Week 5 Report — AromaType Sprint 2 Review

**Team:** AromaType  
**Sprint:** Sprint 2 (Week 5)  
**Date:** 2026-07-01  
**Sprint Goal:** Ship MVP v2 — fix UAT failures from Sprint 1, add checkout stub, improve web shop UX; deliver quality requirements, integration tests, and CI pipeline.

---

## Index

| # | Item | Link |
|---|------|------|
| 1 | Sprint Goal | [below](#sprint-goal) |
| 2 | MVP v2 summary | [below](#mvp-v2-summary) |
| 3 | Customer feedback table | [below](#customer-feedback-addressed) |
| 4 | Architecture summary | [below](#architecture-summary) |
| 5 | New ADRs | [ADR-003](../../docs/architecture/adr/0003-llm-provider.md), [ADR-004](../../docs/architecture/adr/0004-jwt-web-auth.md) |
| 6 | Dynamic view diagram | [recommend-flow.puml](../../docs/architecture/dynamic-view/recommend-flow.puml) |
| 7 | Quality requirements | [quality-requirements.md](../../docs/quality-requirements.md) |
| 8 | Quality requirement tests | [quality-requirement-tests.md](../../docs/quality-requirement-tests.md) |
| 9 | Testing strategy | [testing.md](../../docs/testing.md) |
| 10 | Development process | [development-process.md](../../docs/development-process.md) |
| 11 | CI pipeline | [.github/workflows/ci.yml](../../.github/workflows/ci.yml) |
| 12 | CI status | [below](#ci-status) |
| 13 | Sprint Review summary | [sprint-review-summary.md](sprint-review-summary.md) |
| 14 | Retrospective | [retrospective.md](retrospective.md) |
| 15 | Reflection | [reflection.md](reflection.md) |
| 16 | LLM report | [llm-report.md](llm-report.md) |
| 17 | UAT results | [below](#uat-results) |
| 18 | UAT scenarios | [user-acceptance-tests.md](../../docs/user-acceptance-tests.md) |
| 19 | CHANGELOG | [CHANGELOG.md](../../CHANGELOG.md) |
| 20 | Architecture README | [docs/architecture/README.md](../../docs/architecture/README.md) |
| 21 | Component diagram | [component-diagram.svg](../../docs/architecture/static-view/component-diagram.svg) |
| 22 | Deployment diagram | [deployment-diagram.svg](../../docs/architecture/deployment-view/deployment-diagram.svg) |
| 23 | Sequence diagram | [recommend-flow.svg](../../docs/architecture/dynamic-view/recommend-flow.svg) |
| 24 | Definition of Done | [definition-of-done.md](../../docs/definition-of-done.md) |
| 25 | User stories | [user-stories.md](../../docs/user-stories.md) |
| 26 | Roadmap | [roadmap.md](../../docs/roadmap.md) |
| 27 | Contribution table | [below](#contribution-table) |
| 28 | Screenshots | [images/](images/) |
| 29 | Demo video | [below](#demo-video) |
| 30 | Sprint Review notes | [sprint-review-summary.md](sprint-review-summary.md) |
| 31 | Retrospective outcomes | [retrospective.md](retrospective.md) |

---

## Sprint Goal

> Ship MVP v2: resolve all Sprint 1 UAT failures, add checkout payment stub, deliver quality requirements with automated integration tests and CI, and publish architecture documentation (ADRs, dynamic view, development process).

---

## MVP v2 Summary

MVP v2 addresses the four critical and four medium-priority items from the Sprint 1 UAT session with customer @pavorkmert:

| Change | Feedback item | Status |
|--------|--------------|--------|
| Cart tied to authenticated session; cleared on logout | #4 (critical bug) | ✅ Done |
| Checkout page with phone format and order confirmation | #9 (payment stub) | ✅ Done |
| Cart moved to primary nav; favourites to profile | #5 | ✅ Done |
| Square fragrance images on all card surfaces | #10 | ✅ Done |
| Results page padding fixed on mobile | regression | ✅ Done |
| Duplicate "Retake survey" button removed | #6 | ✅ Done |

New backend capabilities (non-visible to user but required for MVP v2):
- Web marketplace backend: JWT auth, order domain, `/api/web/*` routes
- Integration test suite (`backend/integration/`) with 20+ tests
- CI pipeline (unit tests + integration tests with real Postgres)
- Three quality requirements (QR-01/02/03) with automated QRTs

---

## Customer Feedback Addressed

| # | Feedback (Sprint 1 Review) | Priority | Status |
|---|---------------------------|----------|--------|
| 1 | Survey methodology must be scientifically grounded | 🔴 High | 🔄 In progress (Sprint 3) |
| 2 | Web shop must open inside TMA | 🔴 High | ✅ Done |
| 3 | Seamless auth: TMA → web shop without second login | 🔴 High | ✅ Done |
| 4 | Bug: cart persists after logout | 🔴 High | ✅ Done |
| 5 | Swap cart/favourites in navigation | 🟡 Medium | ✅ Done |
| 6 | Remove duplicate "Retake survey" button | 🟡 Medium | ✅ Done |
| 7 | Remove/redesign "Go to Shop" button | 🟡 Medium | ✅ Done |
| 8 | Remove blue button mismatching palette | 🟡 Medium | ✅ Done |
| 9 | Add payment stub (confirmation screen) | 🟡 Medium | ✅ Done |
| 10 | Add fragrance bottle images to TMA cards | 🟢 Low | ✅ Done |

---

## Architecture Summary

Three views are published and maintained in `docs/architecture/`:

| View | File | What it shows |
|---|---|---|
| Static | `static-view/component-diagram.puml` | Components, layers, external systems |
| Dynamic | `dynamic-view/recommend-flow.puml` | Survey → LLM → recommendation flow |
| Deployment | `deployment-view/deployment-diagram.puml` | Docker containers on university VM |

Three ADRs are recorded:

| ID | Title | Addresses |
|---|---|---|
| ADR-002 | Telegram-only Authentication | QR-03 |
| ADR-003 | OpenRouter as LLM Provider | QR-01, QR-02 |
| ADR-004 | JWT for Web Marketplace Authentication | QR-03 |

---

## CI Status

CI pipeline: `.github/workflows/ci.yml`

Two jobs:
- `unit-tests` — `go test ./internal/... -v -coverprofile=coverage.out`
- `integration-tests` — real Postgres 16 service; `go test ./integration/... -v -timeout 120s`

All three QRTs (latency p95 ≤ 200 ms, health 200, 401 on unauthenticated) are enforced in CI.

> Screenshot: `images/ci-green.png` _(add after first successful CI run)_

---

## UAT Results

UAT scenarios executed during Sprint 2 Review with @pavorkmert:

| Scenario | Result | Notes |
|----------|--------|-------|
| UAT-01: TMA survey → recommendations → web shop | ✅ Pass | Seamless; no second login required |
| UAT-02: Search → product → add to cart | ✅ Pass | Single search bar; colour consistent |
| UAT-03: Auth → cart → remove → logout → cart empty | ✅ Pass | Cart cleared on logout |
| UAT-04: Checkout flow — cart → checkout → confirmation | ✅ Pass | Phone format input; confirmation screen shown |
| UAT-05: Favourites round-trip — add, view, remove | ✅ Pass | State consistent before and after login |

Full UAT scenario definitions: [docs/user-acceptance-tests.md](../../docs/user-acceptance-tests.md)

---

## Contribution Table

| Team member | GitLab | Primary contributions this sprint |
|-------------|--------|----------------------------------|
| Matvey Gerasimov | @matvei | Backend: web auth, JWT, order domain, integration tests, CI, ADRs, architecture docs |
| Nikita Ionov | @n.ionov | Backend review, survey methodology research |
| Danil Lebedev | @dan.lebedev | Frontend: checkout page, nav fixes, image fixes, TMA-in-shop |
| Polina | @polina | Frontend: seamless auth, cart session fix, favourites fixes |

---

## Demo Video

> Link to be added after Sprint Review recording is uploaded to Yandex Disk.
> Recording permission confirmed by customer in Sprint 1 Review session.
