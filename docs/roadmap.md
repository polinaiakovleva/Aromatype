# Roadmap — AromaType

This roadmap tracks the planned evolution of AromaType across MVP versions. It is a living
document, updated as scope is refined and delivered.

---

## MVP v1 — TMA core flow + Web shop foundation (current)

**Status:** Done — delivered in Sprint 1 (see [Sprint 1 milestone](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1))

**Goal:** Deliver the complete TMA recommendation flow and the web shop foundation needed
for a user to discover, browse, and add fragrances to a cart.

| Story | Title |
|-------|-------|
| US-01 | Launch app from Telegram bot |
| US-02 / US-21a | Complete lifestyle survey |
| US-03 | Generate scent profile via LLM |
| US-04 | Receive fragrance recommendations |
| US-05 | Plain-language recommendation explanation |
| US-13 | Go to web shop from TMA card |
| US-14 | Browse fragrance catalogue on web shop |
| US-16 | Authenticate via Telegram on web shop |
| US-19 | Add to cart |
| US-17 | Add to favourites |
| US-06 | Retake the survey |
| US-07 | View expanded fragrance details |
| US-15 | Search and filter fragrances |
| US-22 | Fragrance detail page on web shop |

---

## MVP v2 — Web shop checkout + TMA enhancements (next)

**Status:** Planned, not yet started

**Goal:** Complete the purchase flow on the web shop and add quality-of-life improvements
to the TMA recommendation experience.

| Story | Title |
|-------|-------|
| US-20 | Checkout with stubbed payment |

---

## MVP v3 — Personalisation and retention (future)

**Status:** Not yet planned in detail

**Goal:** Give returning users reasons to come back — saved preferences, history, and
account-based features built on top of the Telegram-based identity established in MVP v1/v2.

| Story | Title |
|-------|-------|
| US-10 | View recommendation history |
| US-18 | View order history |
| US-21 | Loading and error states (could be pulled earlier if time allows) |

---

## Explicitly out of scope for the course

| Story | Title | Reason |
|-------|-------|--------|
| US-11 | Admin panel for fragrance database | Catalogue seeded manually; not core product value for this course |
| US-08 (removed) | Share recommendation card | Not confirmed by client; low value relative to effort |
| US-09 (removed) | Survey for gift recipient | Complicates UX; no confirmed demand |
| US-12 (removed) | Sample ordering | Requires payment, logistics, and supplier integration out of course scope |

---

## Notes

- MVP version assignment is tracked per-issue via the `mvp-v1` / `mvp-v2` label (or custom
  field, where supported).
- A story may move between MVP versions during backlog refinement if priorities or customer
  feedback change. Any such move will be reflected here and explained in the relevant issue.
- Real payment provider integration (replacing the US-20 stub) is intentionally deferred
  beyond this roadmap's current horizon and depends on a provider decision with the client.