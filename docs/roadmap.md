# Roadmap — AromaType

This roadmap tracks the planned evolution of AromaType across MVP versions and Sprints.
Updated for Assignment 4 / Sprint 2.

---

## MVP v1 — TMA core flow + Web shop foundation ✅ Done

**Delivered in Sprint 1.**

| Story | Title | Status |
|-------|-------|--------|
| US-01 | Launch app from Telegram bot | ✅ Done |
| US-02 / US-21a | Complete lifestyle survey | ✅ Done |
| US-03 | Generate scent profile via LLM | ✅ Done |
| US-04 | Receive fragrance recommendations | ✅ Done |
| US-05 | Plain-language recommendation explanation | ✅ Done |
| US-06 | Retake the survey | ✅ Done |
| US-07 | View expanded fragrance details | ✅ Done |
| US-13 | Go to web shop from TMA card | ✅ Done |
| US-14 | Browse fragrance catalogue on web shop | ✅ Done |
| US-15 | Search and filter fragrances | ✅ Done |
| US-16 | Authenticate via Telegram on web shop | ✅ Done |
| US-17 | Add to favourites | ✅ Done |
| US-19 | Add to cart | ✅ Done |
| US-22 | Fragrance detail page on web shop | ✅ Done |

---

## Sprint 2 — Quality, testing, and checkout (current)

**Status:** Complete — [Sprint 2 milestone](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/2)

**Sprint Goal:** Deliver automated test coverage for critical backend and frontend modules,
implement quality gates in CI, address customer feedback from the Sprint 1 Review, and
deliver the stubbed checkout flow.

| PBI | Title | Type |
|-----|-------|------|
| QR-01–03 | Quality requirements defined and automated | Quality |
| QRT-01–03 | Automated quality requirement tests in CI | Quality |
| Backend unit tests | auth, matching, cart services ≥30% coverage | Testing |
| Frontend unit tests | survey state, recommendation card ≥30% coverage | Testing |
| Integration tests | /recommend latency, LLM failure, cart API | Testing |
| staticcheck in CI | Additional QA check | Quality |
| US-20 | Checkout with stubbed payment | Feature |
| Customer feedback PBIs | Based on Sprint Review + UAT results | Feature |

**Quality and automation work started in Sprint 2 must continue in all later Sprints.**
CI checks, coverage thresholds, and QRTs are maintained project assets — not
one-time submission evidence.

---

## MVP v2 — Checkout and retention (next Sprint)

**Status:** Planned

| Story | Title |
|-------|-------|
| US-20 | Checkout with stubbed payment (if not completed in Sprint 2) |
| US-10 | View recommendation history |
| US-18 | View order history |
| US-21 | Loading and error states |

---

## MVP v3 — Real payment integration (future)

**Status:** Not yet planned in detail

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

## Notes

- MVP version is tracked per-issue via `mvp-v1` / `mvp-v2` labels in GitLab.
- Quality requirements, QRTs, CI checks, and coverage thresholds established in
  Sprint 2 apply to all future Sprints unless explicitly superseded.
- Real payment provider integration depends on a client decision and is intentionally
  deferred beyond the current roadmap horizon.