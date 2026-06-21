# Sprint 1 Retrospective — AromaType

## What went well

1. **Team velocity exceeded the planned Sprint scope.** Beyond the four Must Have stories
   originally planned for the web shop (US-14, US-16, US-19, plus TMA's US-13), the team
   also delivered five Should/Could Have stories (US-06, US-07, US-15, US-17, US-22) within
   the same Sprint — completing nearly the entire MVP v1 + v2 backlog ahead of schedule.

2. **Decomposing large stories into supporting PBIs worked well in practice.** Splitting
   US-14, US-16, and US-19 into smaller backend/frontend tasks (e.g. US-14.1, US-14.2,
   US-14.3) made it possible for Polina and Danil to work on the catalogue and cart in
   parallel without blocking each other.

3. **The issue-linked PR workflow made evidence-gathering for this report straightforward.**
   Because every merge request closed a specific issue and followed the branch naming
   convention, reconstructing what was delivered and by whom for `docs/user-stories.md`
   and the Moodle PDF took far less effort than expected.

## What did not go well

1. **Story Point estimates were set before some stories were decomposed**, which meant
   the original 13-point estimates for US-14 and US-19 did not cleanly map onto the sum
   of their child SBIs once those were estimated separately.

2. **MVP version labelling lagged behind actual delivery.** Several stories were
   implemented and merged before their `mvp-v1`/`mvp-v2` label was updated to reflect
   that they had, in practice, become part of the v1 increment — `docs/roadmap.md` and
   `docs/user-stories.md` needed a manual correction pass after the fact rather than
   staying continuously in sync.

3. **GitLab board configuration required manual filtering** instead of a persistent
   scoped board (Milestone-bound board), since the team's GitLab tier does not support
   board-level Milestone binding — this is easy to lose track of if the filter is cleared.

## Action points

1. **Re-estimate parent stories after decomposition.** Going forward, when a story is
   split into supporting PBIs during Sprint Planning, the team will treat the sum of the
   SBI estimates as authoritative and update the parent story's points to match, rather
   than leaving the original pre-decomposition estimate in place.

2. **Review MVP version labels at the end of every Sprint, not just at planning time.**
   Add a short end-of-Sprint checklist step where the team confirms that `mvp-v1`/`mvp-v2`
   labels on GitLab issues match what was actually delivered, before updating
   `docs/roadmap.md` and `docs/user-stories.md`.
