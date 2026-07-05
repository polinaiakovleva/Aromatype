# Sprint Review Summary — Sprint 3 (Week 5)

## Meeting details

| Field | Value |
|-------|-------|
| Date | Attempted for the week of 29 June – 5 July 2026 (Sprint 3) |
| Status | **Not conducted** — customer was unavailable |
| Platform | — |
| Recording | N/A — meeting did not take place |

## Participants

| Role | Identifier |
|------|-----------|
| Customer representative | @pavorkmert (Mark) |

---

## What happened

A formal Sprint Review meeting was proposed to demonstrate the completed MVP v2
increment (Aroma Type System v2 with deterministic scoring, gender-aware
recommendations, catalogue pagination, checkout, and the maintained architecture
documentation) and to conduct customer-executed UAT for all five active scenarios
(UAT-01 through UAT-05, including the two new Assignment 5 scenarios). Mark was not
available to meet during the proposed window.

No recording, transcript, or customer-executed UAT session exists for this reporting
period as a result. All quality, testing, and delivery work for Sprint 3 was completed
regardless — see [`reports/week5/README.md`](./README.md) for the full delivered
increment.

Following the missed meeting window, the team reached out to Mark via Telegram this
week and shared a brief update on the delivered MVP v2 increment. His informal
response was positive across the board.

This informal exchange does **not** substitute for a recorded Sprint Review with
explicit, demonstrated approval of the MVP v2 scope and the new aroma type
methodology specifically. A follow-up call is planned for next week to walk through
the increment together and obtain that confirmation directly.

---

## Sprint Goal reviewed (planned, not yet confirmed with customer)

Deliver a scientifically-grounded aroma type classification system (MVP v2), document
the system's architecture (static, dynamic, deployment views and ADRs), and respond to
Sprint 2 customer feedback on survey methodology and checkout.

## Delivered increment (planned, not yet demonstrated to customer)

- Deterministic aroma type scoring (Amplifier / Transformer / Refiner / Reactor) based
  on the research brief Mark referenced in the Sprint 1 Review, replacing the earlier
  ad-hoc question weighting
- LLM used only for explanation text generation, not classification — improves
  reliability against LLM provider outages
- Gender-aware fragrance matching and catalogue "matches your aroma type" markers
- Catalogue pagination (40 items/page, infinite scroll, navigation-persistent state)
- Checkout with payment stub (US-20)
- Seamless TMA → web shop authentication
- Full architecture documentation (static/dynamic/deployment views, 4 ADRs) and hosted
  documentation site

## UAT results

Not executed with the customer this reporting period — see
[`docs/user-acceptance-tests.md`](../../docs/user-acceptance-tests.md) for scenario
definitions. Internal verification of all 5 scenarios (UAT-01–05) was completed by the
team ahead of the intended review; results are recorded there as team-verified, not
customer-executed, and are explicitly marked as pending customer confirmation.

## Architecture and quality evidence (not yet discussed with customer)

Not discussed, since no meeting took place. Architecture documentation and quality
requirement traceability are available for review at any time via the hosted
documentation site: http://aromatype-86047c.pages.pg.innopolis.university

---

## Approvals or requested changes

None obtained — no meeting took place. No customer-driven scope changes were made
this Sprint as a result.

---

## Risks

- **Formal customer sign-off is outstanding** for MVP v2 and the new aroma type
  methodology, which was the customer's own most significant feedback point from
  Sprint 1. Until reviewed, there is a risk the new methodology does not fully match
  what Mark expects, even though it is built directly from the research brief he
  referenced.
- Recurring pattern: this is the second Sprint Review in a row that could not be
  scheduled successfully (see [`reports/week3/customer-review-summary.md`](../week3/customer-review-summary.md)
  for the Assignment 3 precedent). This is flagged as a process risk in
  [`reports/week5/retrospective.md`](./retrospective.md).

---

## Action points

| # | Action | Owner | Due |
|---|--------|-------|-----|
| 1 | Hold the follow-up call next week to demonstrate the increment live and obtain explicit recorded approval of MVP v2 and the aroma type methodology, building on the positive informal feedback already received via Telegram | Nikita | Next Sprint |
| 2 | Conduct the full Sprint Review with recorded customer-executed UAT for UAT-01–05 | Whole team | Next Sprint |
| 3 | Obtain explicit recorded approval of MVP v2 and the new aroma type methodology | Nikita | Next Sprint |
| 4 | Produce `sprint-review-transcript.md` (or notes) once the meeting takes place | Nikita / Madina | After meeting |

---

## Note for the report index

Since the formal Sprint Review could not be conducted this week,
[`reports/week5/README.md`](./README.md) states that customer approval evidence for
MVP v2 is pending and will follow once the meeting is rescheduled. Internal
verification results are presented transparently as team-verified, not as a
substitute for customer sign-off.