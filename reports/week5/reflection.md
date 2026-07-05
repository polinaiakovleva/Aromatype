# Week 5 Reflection — AromaType

## Learning points

### Architecture documentation

Writing the static, dynamic, and deployment views forced the team to make explicit
decisions that had previously lived only in code and conversation. The most valuable
outcome was discovering that the dynamic view could not simply be extended — the
original diagram showed the LLM performing classification, which stopped being true
once the deterministic scoring engine was introduced. Recognising that architecture
documentation can become *actively misleading*, not just incomplete, was a more
important lesson than the mechanics of drawing the diagrams themselves.

### ADRs

Writing ADRs after the fact (for decisions already made in earlier Sprints, such as
Go/Gin, Telegram-only auth, and OpenRouter) was harder than writing one at decision
time, because the team had to reconstruct the reasoning and trade-offs from memory
rather than capturing them fresh. This is itself a lesson: ADRs are more valuable when
written at the moment a decision is made, not retrofitted later.

### Deterministic classification vs. LLM

Rebuilding the aroma type methodology surfaced a broader architectural principle: using
an LLM for a task that can be done deterministically (classification from fixed rules)
trades reliability for no real benefit. Moving classification into plain Go code and
restricting the LLM to text generation measurably improved the system's fault-tolerance
story (relevant to QR-03) and made the logic unit-testable in a way the previous
LLM-only approach never was.

### Configuration and workflow documentation

Writing `docs/development-process.md` required actually looking at how branches and
MRs were used in practice rather than describing an idealised process. This surfaced a
useful discipline: documentation that describes reality, verified against the commit
history, is more trustworthy than documentation written from intention.

### Customer engagement

For the second Sprint in a row, a planned Sprint Review with the customer could not be
held (see [`reports/week5/sprint-review-summary.md`](./sprint-review-summary.md)). This
is a recurring pattern the team needs to address directly rather than treating each
instance as an isolated scheduling problem — see the retrospective for the concrete
change planned.

---

## Validated assumptions

| Assumption | Source | Status |
|------------|--------|--------|
| Deterministic scoring is a viable, testable alternative to LLM-based classification | Sprint 3 implementation, aroma_scoring_test.go | ✅ Confirmed |
| Removing the LLM from the classification critical path improves fault tolerance without hurting output quality | Sprint 3 implementation and manual verification | ✅ Confirmed |
| Architecture views, once written, would only need incremental updates | Diagram review conducted this Sprint | ❌ Rejected — the dynamic view required a structural split (legacy vs. new flow), not an incremental edit |
| Gender-aware filtering could reuse the existing family-matching logic without duplication | perfume_families.go refactor into shared core + two consumers | ✅ Confirmed |
| Catalogue state (scroll position, loaded pages) needed only session-level persistence, not full state management | Investigation into the black-screen/scroll-reset bug | ❌ Rejected — required a proper in-memory context lifted above the route boundary, not a lighter-weight fix |
| Scheduling a Sprint Review close to the assignment deadline is workable | Two consecutive Sprints where the review could not be held | ❌ Rejected — see retrospective action point |

---

## Friction and gaps

- **Formal customer sign-off is outstanding for MVP v2**, including the new aroma type
  methodology — the customer's own top feedback item from Sprint 1. Team-verified UAT
  results exist but are not a substitute for customer confirmation.
- **`internal/transport/http` coverage remains at 29.2%**, marginally below the 30%
  threshold, carried over from Assignment 4 as a documented exception.
- **Dev/prod `docker-compose` network configuration has diverged** and was patched
  manually rather than fixed in the committed configuration — documented as debt in
  `docs/architecture/README.md`, not yet resolved.
- **ADR retrofitting** for earlier architectural decisions was slower and less precise
  than writing them at decision time would have been.
- **Recurring Sprint Review scheduling failure** — two consecutive Sprints without a
  successful customer session is a process problem, not a one-off.

---

## Planned response

| Finding | Planned action | Affected artifacts |
|---------|---------------|-------------------|
| Sprint Review scheduling keeps failing | Propose the Sprint Review date in the first half of the Sprint, not the final days, starting next Sprint | `docs/roadmap.md`, next Sprint milestone |
| MVP v2 methodology unconfirmed by customer | Prioritise rescheduling; bring dated screen recordings if a live session cannot be arranged in time | `reports/week5/sprint-review-summary.md`, next Sprint's review docs |
| transport/http coverage gap persists | Add handler tests as part of the next Sprint's testing work, not deferred indefinitely | `docs/testing.md`, next Sprint backlog |
| docker-compose network debt | Reconcile dev/prod configs before adding further containers | `docs/architecture/README.md`, infrastructure backlog |
| ADRs retrofitted after the fact | Write new ADRs at the moment of decision going forward, not at documentation-catch-up time | `docs/architecture/adr/`, team working agreement |