# User Stories — Current Index

This file is the authoritative current registry of stable user-story IDs and their
issue-tracker membership. For the full historical Assignment 2 statements, notes, and
constraints, see [`reports/week2/user-stories.md`](../reports/week2/user-stories.md)
(preserved as-is, not modified during migration).

Each active story below has a corresponding GitLab issue. The full user-story statement,
MoSCoW priority, and notes/constraints are copied into the issue body at migration time.

---

## Active stories

### Must Have

| ID | Short title | MoSCoW priority | Issue | Requirement status | Work Status | Sprint |
|---|---|---|---|---|---|---|
| US-01 | Launch app from Telegram bot | Must Have | [#6](FILL: link) | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-02 | Display survey questions step by step | Must Have | [#7](FILL: link) | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-21a | Submit survey and transition to results | Must Have | [#8](FILL: link) | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-03 | Generate scent profile via LLM | Must Have | [#9](FILL: link) | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-04 | Receive fragrance recommendations | Must Have | [#10](FILL: link) | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-05 | Plain-language recommendation explanation | Must Have | [#11](FILL: link) | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-14 | Browse fragrance catalogue on web shop | Must Have | [FILL: #N] | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-16 | Authenticate via Telegram on web shop | Must Have | [FILL: #N] | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-19 | Add to cart | Must Have | [FILL: #N] | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-17 | Add to favourites | Must Have | [FILL: #N] | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |

### Should Have

| ID | Short title | MoSCoW priority | Issue | Requirement status | Work Status | Sprint |
|---|---|---|---|---|---|---|
| US-13 | Go to web shop from TMA card | Should Have | [#12](FILL: link) | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-06 | Retake the survey | Should Have | [FILL: #N] | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-07 | View expanded fragrance details | Should Have | [FILL: #N] | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-15 | Search and filter fragrances | Should Have | [FILL: #N] | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-22 | Fragrance detail page on web shop | Should Have | [FILL: #N] | Active | Done | [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1) |
| US-20 | Checkout with stubbed payment | Should Have | [FILL: #N] | Active | To Do | — |

### Could Have

| ID | Short title | MoSCoW priority | Issue | Requirement status | Work Status | Sprint |
|---|---|---|---|---|---|---|
| US-10 | View recommendation history | Could Have | [FILL: #N] | Active | To Do | — |
| US-18 | View order history | Could Have | [FILL: #N] | Active | To Do | — |
| US-21 | Loading and error states | Could Have | [FILL: #N] | Active | To Do | — |

### Won't Have

| ID | Short title | MoSCoW priority | Issue | Requirement status | Work Status | Sprint |
|---|---|---|---|---|---|---|
| US-11 | Admin panel for fragrance database | Won't Have | — | Active | — | — |

---

## Removed stories

| ID | Short title | MoSCoW priority | Issue | Requirement status | Work Status | Sprint |
|---|---|---|---|---|---|---|
| US-08 | Share recommendation card | — | — | Removed | — | — |
| US-09 | Answer survey for a gift recipient | — | — | Removed | — | — |
| US-12 | Sample ordering | — | — | Removed | — | — |

---

## Supporting PBIs (Sprint 1 / MVP v1)

These are not user stories but were decomposed from US-14, US-16, and US-19 during
Sprint Planning (see Activity 3) to give developers a clear, independently startable
unit of work. They are tracked as separate issues and linked to their parent story.

| SBI ID | Parent story | Title | Work Status | Issue |
|---|---|---|---|---|
| US-14.1 | US-14 | Backend catalogue API with pagination | Done | [FILL: #N] |
| US-14.2 | US-14 | Frontend catalogue page | Done | [FILL: #N] |
| US-14.3 | US-14 | Individual product page | Done | [FILL: #N] |
| US-16.1 | US-16 | Telegram Login Widget integration | Done | [FILL: #N] |
| US-16.2 | US-16 | Backend session verification and protected routes | Done | [FILL: #N] |
| US-19.1 | US-19 | Backend cart API | Done | [FILL: #N] |
| US-19.2 | US-19 | Cart state management on frontend | Done | [FILL: #N] |
| US-19.3 | US-19 | Cart page UI | Done | [FILL: #N] |

A parent user story (US-14, US-16, US-19) is marked **Done** only when all of its
supporting SBIs above are completed and its acceptance criteria are verified.

---

## Notes

- Stable IDs are never reused or renumbered. Gaps in the sequence (e.g. no US-12) are expected.
- `docs/user-stories.md` is the current registry only — it does not replicate full story
  text, notes, or constraints. See the linked issue or `reports/week2/user-stories.md`
  for full content.
- Work Status values follow the canonical shared meanings in `Process_Requirements.md`
  (To Do / In Progress / Done).
- MVP version assignment (mvp-v1 / mvp-v2 / mvp-v3) is tracked per-issue via label and
  summarised in [`docs/roadmap.md`](./roadmap.md). MoSCoW priority and MVP version are
  independent dimensions — a Must Have story is not automatically mvp-v1, and several
  Should/Could Have stories (US-06, US-07, US-15, US-17, US-22) were pulled into mvp-v1
  ahead of schedule once implemented.
