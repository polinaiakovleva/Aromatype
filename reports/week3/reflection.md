# Week 3 Reflection — AromaType

## Learning points

### Product Backlog migration

Migrating from a flat markdown file (`reports/week2/user-stories.md`) into issue-based
tracking forced the team to confront ambiguity that the document format had let slide.
Several stories that looked complete on paper (e.g. US-02) turned out to bundle multiple
independent pieces of work once we tried to write a single set of acceptance criteria for
them — this is what led to splitting US-02 into US-02 and US-21a during Activity 2, before
migration even started.

Preserving stable IDs through the migration was straightforward in principle but required
discipline in practice — it was tempting to let the GitLab-assigned issue number become the
"real" identifier in conversation. Keeping `docs/user-stories.md` as the single authoritative
index, separate from the GitLab issue number, helped keep this distinction clear for the team.

### Backlog refinement and estimation

Estimating in Story Points using the Modified Fibonacci sequence surfaced disagreement
about story size that MoSCoW prioritisation alone had hidden. US-14 (catalogue) and US-19
(cart) were both rated 13 points — clearly large — which is what motivated decomposing them
into supporting PBIs (US-14.1–14.3, US-19.1–19.3) rather than estimating and assigning them
as single units.

### Sprint Planning and execution

The team moved faster than the original Sprint Goal anticipated. Several Should/Could Have
stories originally planned for MVP v2 (US-06, US-07, US-15, US-17, US-22) were implemented
within Sprint 1 alongside the core Must Have scope. This was a positive surprise but also
revealed that our initial Sprint capacity estimate (37 SP for the planned v1 scope) was
conservative relative to actual team velocity.

### Workflow enforcement

Requiring every PR to close an issue via `Closes #N` and follow the
`<issue-number>-short-description` branch naming convention added a small amount of
process overhead but made it much easier to verify, after the fact, that every delivered
PBI had a corresponding reviewed merge request — which was directly useful for compiling
this report's evidence and for completing `docs/user-stories.md`.

### Customer review

A formal Sprint Review meeting could not be conducted this week — Mark was unavailable
during the proposed window. The team shared a brief preview of the MVP v1 increment and
design informally via Telegram ahead of the meeting; his informal reaction to both was
positive. However, this does not substitute for a recorded Sprint Review with explicit
scope approval, which has been rescheduled for next week (see
[`customer-review-summary.md`](./customer-review-summary.md)).

This is itself a learning point: scheduling a Sprint Review with enough lead time, rather
than close to the assignment deadline, would reduce the risk of this kind of slip. The
team will propose the next Sprint Review date earlier in the Sprint going forward.

---

## Validated assumptions

| Assumption | Source | Status |
|------------|--------|--------|
| OpenRouter + GPT-4o mini is suitable for production scent profile generation | MVP v0 spike, confirmed in Sprint 1 | ✅ Confirmed |
| Telegram Login Widget + bot-token hash verification works identically to TMA initData | US-16 implementation | ✅ Confirmed |
| Cart can persist reliably via Telegram user ID without a separate account system | US-19 implementation | ✅ Confirmed |
| Splitting large stories (US-02, US-14, US-16, US-19) into supporting PBIs makes Sprint execution clearer | Sprint 1 retrospective observation | ✅ Confirmed |
| Should/Could Have stories could realistically be pulled into the current Sprint without breaking the Must Have scope | Sprint 1 actual delivery (US-06, US-07, US-15, US-17, US-22 delivered alongside Must Have) | ✅ Confirmed |
| MVP v1 increment and design direction are acceptable to the customer | Informal Telegram feedback (formal Sprint Review pending) | ✅ Positively received informally — formal confirmation pending |

---

## Friction and gaps

- **Estimation calibration:** Story Points for US-14, US-16, and US-19 were set before
  decomposition; once split into SBIs, the sum of sub-task estimates did not always match
  the parent story's original point value exactly. The team needs a clearer rule for
  whether parent-story points are re-derived from children or kept fixed.
- **MVP version vs MoSCoW confusion:** Several Should/Could Have stories ended up in MVP v1
  ahead of schedule, which is a positive outcome but exposed that MVP version and MoSCoW
  priority were not always kept clearly distinct when planning was first done in Activity 2/3.
- **GitLab board scoping:** The team's GitLab tier does not support scoped boards
  (board-level Milestone binding), so the Sprint Backlog board relies on a manually applied
  filter rather than a persistent board configuration — this needs to be re-applied if the
  filter is ever cleared.
- **Checkout (US-20) remains unstarted:** explicitly deferred to MVP v2 as planned, but the
  stubbed-payment approach has not yet been validated with the client beyond the original
  verbal agreement in Week 2.
- **Formal Sprint Review not yet conducted:** explicit recorded customer approval of the MVP v1 scope, Product Backlog, and Sprint Backlog is still outstanding and is the most pressing open item going into next week.

---

## Planned response

| Finding | Planned action | Affected artifacts |
|---------|---------------|-------------------|
| Estimation/decomposition mismatch | Adopt a team rule: parent story points are descriptive only once decomposed; SBI points are authoritative for capacity planning | `docs/definition-of-done.md`, future Sprint Planning |
| MVP version / MoSCoW distinction unclear during planning | Explicitly review and confirm MVP version label on every PBI during backlog refinement, not just at Sprint Planning time | `docs/roadmap.md`, GitLab labels |
| Scoped boards unavailable | Document the manual filter URL in `docs/user-stories.md` notes so any team member can reconstruct the Sprint Backlog view | `docs/user-stories.md` |
| US-20 (checkout) not started | Move to next Sprint's planning; confirm stub approach with Mark again at Sprint Review | `docs/roadmap.md`, next Sprint milestone |
| Sprint Review not conducted this week | Reschedule and hold the full Sprint Review next week per Assignment 3 Part 9 | `reports/week3/customer-review-summary.md`, `reports/week3/customer-review-transcript.md` |
