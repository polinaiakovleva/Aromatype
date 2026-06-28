# AromaType — Week 3 Report

**Project:** AromaType — AI-powered personalised fragrance recommendations (Telegram Mini App + Web Shop)
**License:** [MIT](../../LICENSE)

This is the canonical public Week 3 report and submission index for Assignment 3.

---

## Table of contents

1. [Scope Since Assignment 2](#scope-since-assignment-2)
2. [Customer Feedback Addressed](#customer-feedback-addressed)
3. [Product Backlog](#product-backlog)
4. [Sprint Backlog and MVP v1](#sprint-backlog-and-mvp-v1)
5. [PBI Types, Statuses, and Workflow](#pbi-types-statuses-and-workflow)
6. [Roadmap](#roadmap)
7. [Verification Evidence](#verification-evidence)
8. [Product Status](#product-status)
9. [Contribution Traceability](#contribution-traceability)
10. [Release and Changelog](#release-and-changelog)
11. [Repository Workflow Artifacts](#repository-workflow-artifacts)
12. [MVP v1 Access](#mvp-v1-access)
13. [Customer Review](#customer-review)
14. [Reflection, Retrospective, LLM Report](#reflection-retrospective-llm-report)

---

## Scope Since Assignment 2

In Assignment 2, user stories were documented in
[`reports/week2/user-stories.md`](../week2/user-stories.md) and the initial proposed
MVP v1 scope (US-01–US-05, TMA core flow) was negotiated with the customer.

For Assignment 3, all active stories were migrated into GitLab issues and the Product
Backlog was refined: two stories were split (US-02 → US-02 + US-21a), the web shop
component was added in full (US-13, US-14, US-15, US-16, US-17, US-19, US-22), and
several Should/Could Have stories originally planned for MVP v2 were pulled forward and
delivered within Sprint 1 alongside the Must Have scope.

Current state: [`docs/user-stories.md`](../../docs/user-stories.md)
Historical Assignment 2 record: [`reports/week2/user-stories.md`](../week2/user-stories.md)

---

## Customer Feedback Addressed

| Assignment 2 feedback point (Mark, 11 June 2026) | Addressed in MVP v1 |
|---|---|
| Add a shopping cart to the web shop | ✅ US-19 implemented and delivered |
| Web shop should be a full e-commerce store with online payment | ✅ Catalogue, auth, and cart delivered; payment intentionally stubbed (US-20, planned MVP v2) per Mark's own direction |
| Database schema (perfume table) approved as presented | ✅ Implemented as approved, seeded with 150 entries |
| TMA "Buy" button should link to web shop product page | ✅ US-13 implemented |

---

## Product Backlog

- **Board/view:** [Product Backlog](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards)
- **Current registry:** [`docs/user-stories.md`](../../docs/user-stories.md)
- **Total Product Backlog size:** 129 Story Points

---

## Sprint Backlog and MVP v1

- **Sprint Backlog board/view:** [Sprint 1 Backlog](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/boards) (filtered by Milestone = Sprint 1)
- **Sprint milestone (authoritative Sprint Goal, dates, scope):** [Sprint 1](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/milestones/1)
- **Total current Sprint size:** 97 Story Points
- **MVP version view:** [Issues labelled `mvp-v1`](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/issues?label_name[]=mvp-v1)

### Selected MVP v1 scope

MVP v1 delivers the complete TMA recommendation flow integrated with the web shop
foundation: launch → survey → AI scent profile → recommendations with explanation →
"Buy" button → web shop catalogue → Telegram authentication → cart. Several Should/Could
Have enhancements (retake survey, expanded fragrance details, search and filters,
favourites, product detail page) were also completed within this increment — see
[`docs/roadmap.md`](../../docs/roadmap.md) for the full MVP v1 story list.

---

## PBI Types, Statuses, and Workflow

PBI types, Work Status values, requirement status, MoSCoW priority, Sprint milestone
usage, MVP version tracking, and task-decomposition approach follow the shared
definitions in [`Process_Requirements.md`](https://gitlab.pg.innopolis.university/swp_26/swp_26/-/blob/main/Process_Requirements.md).

In summary for this project:
- **Types:** User Story (`US-XX`), Other PBI / supporting task (e.g. `US-14.1`), Course Task, Bug Report
- **Work Status:** To Do / In Progress / Done
- **MVP version:** tracked via `mvp-v1` / `mvp-v2` / `mvp-v3` labels
- **Decomposition:** large user stories (US-02, US-14, US-16, US-19) were split into
  smaller supporting PBIs during Sprint Planning so developers could start independently —
  see [`docs/user-stories.md`](../../docs/user-stories.md) for the full SBI mapping

---

## Roadmap

MVP v1 is complete. MVP v2 is planned to focus on completing the checkout/payment flow
(US-20). See [`docs/roadmap.md`](../../docs/roadmap.md) for the full version breakdown
and explicitly out-of-scope items.

---

## Verification Evidence

All MVP v1 PBIs are marked Done in [`docs/user-stories.md`](../../docs/user-stories.md).
Acceptance criteria verification for each PBI is recorded in its corresponding merge
request, per the team [Definition of Done](../../docs/definition-of-done.md). Example
reviewed MR: [!13](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/merge_requests/13) — see also [`images/pr-example.png`](./images/pr-example.png).

---

## Product Status

The TMA (`@aromatype_bot`) and the web shop are both live and integrated: TMA
recommendation cards link directly to web shop product pages, and the web shop supports
Telegram-based login and cart functionality. The fragrance catalogue (150 entries) is
seeded and live in PostgreSQL. The only major MVP v1-adjacent gap is checkout/payment,
which is intentionally stubbed and planned for MVP v2.

### Next steps

- Conduct the formal Sprint Review with the customer (see [Customer Review](#customer-review))
- Begin MVP v2: implement real payment provider integration behind the existing checkout stub (US-20)
- Re-estimate and re-plan Sprint 2 based on the velocity observed in Sprint 1

---

## Contribution Traceability

| Team member | Issues | PRs/MRs | Reviews |
|---|---|---|---|
| Nikita Ionov (@n.ionov) | 6 | 4 | 14 |
| Danil Lebedev (@dan.lebedev) | 5 | 1 | 1 |
| Polina Iakovleva (@p.iakovleva) | 3 | 7 | 1 |
| Matvey Gerasimov (@m.gerasimov) | 3 | 5 | 1 |
| Madina Valetova (@m.valetova) | 1 | 1 | 1 |
| **Total** | **18** | **18** | **18** |

---

## Release and Changelog

- **SemVer release mapped to MVP v1:** [v1.0.0](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/releases/v1.0.0)
- **Changelog:** [`CHANGELOG.md`](../../CHANGELOG.md)

---

## Repository Workflow Artifacts

| Artifact | Link |
|---|---|
| Process Requirements | [`Process_Requirements.md`](https://gitlab.pg.innopolis.university/swp_26/swp_26/-/blob/main/Process_Requirements.md) |
| Roadmap | [`docs/roadmap.md`](../../docs/roadmap.md) |
| Definition of Done | [`docs/definition-of-done.md`](../../docs/definition-of-done.md) |
| Issue templates | [`.gitlab/issue_templates/`](../../.gitlab/issue_templates/) |
| Extended MR template | [`.gitlab/merge_request_templates/Default.md`](../../.gitlab/merge_request_templates/Default.md) |

---

## MVP v1 Access

| Artifact | Link |
|---|---|
| Telegram bot | [@aromatype_bot](https://t.me/aromatype_bot) |
| Web shop | http://10.93.26.174 |
| Run/access instructions | [Root README.md](../../README.md) |
| Public video demonstration | [Watch demo](https://drive.google.com/file/d/1tg2I-xHqJrwc0bK077a6hJwOkB8nV0wI/view?usp=sharing) |

### Screenshots

![Product Backlog board](./images/product-backlog-board.png)
![Sprint Backlog board](./images/sprint-backlog-board.png)
![Sprint milestone](./images/sprint-milestone.png)
![MVP version view](./images/mvp-version-view.png)
![SemVer release](./images/release-v1.0.0.png)
![MVP v1 live](./images/mvp-v1-live.png)
![Example reviewed PR](./images/pr-example.png)

---

## Customer Review

A formal Sprint Review meeting was not conducted this week — the customer was
unavailable during the proposed window. Informal feedback shared via Telegram was
positive on both the MVP v1 increment and the design direction. The formal Sprint
Review, including recorded explicit approval of the MVP v1 scope, has been
**rescheduled for next week**.

See [`customer-review-summary.md`](./customer-review-summary.md) for full details.
No transcript exists yet — it will be added once the rescheduled meeting takes place.

---

## Reflection, Retrospective, LLM Report

- [Week 3 Reflection](./reflection.md)
- [Sprint 1 Retrospective](./retrospective.md)
- [LLM Usage Report](./llm-report.md)
