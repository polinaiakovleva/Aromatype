# Definition of Done — AromaType

This document defines the team's shared minimum completion standard. A Product Backlog
Item (PBI) may be marked **Done** only when all applicable criteria below are satisfied.

---

## General criteria (all PBIs)

A PBI is Done when:

- [ ] Code is implemented and merged into the default branch via an approved Merge Request
- [ ] The MR is linked to its issue (`Closes #N`) and the issue is closed automatically on merge
- [ ] The branch follows the naming convention `<issue-number>-short-description`
- [ ] At least one team member other than the author has reviewed and approved the MR
- [ ] All acceptance criteria listed on the issue are verified and checked off
- [ ] Verification evidence (manual test result, screenshot, or test output) is recorded in the MR
- [ ] No secrets, credentials, or `.env` files are committed
- [ ] `CHANGELOG.md` is updated if the change is user-visible
- [ ] The change does not break the existing smoke-check scenario for MVP v0/v1

## Additional criteria for user-facing PBIs (frontend / UI)

- [ ] Verified on a real Telegram client for TMA changes (local browser testing is not sufficient)
- [ ] No console errors in the browser DevTools
- [ ] UI matches the approved Figma design or an agreed deviation is documented in the issue

## Additional criteria for backend PBIs

- [ ] Endpoint manually tested with at least one success case and one error case
- [ ] Input validation in place for required fields
- [ ] Unit tests added or updated where applicable, and CI passes

## Additional criteria for a user story (parent PBI)

A user story (e.g. US-14) is Done only when:

- [ ] All of its decomposed supporting PBIs (e.g. US-14.1, US-14.2, US-14.3) are Done
- [ ] The end-to-end flow described in the user story statement works as a whole, not just
      in isolated pieces
- [ ] The story's own acceptance criteria (not just its sub-tasks' AC) are verified

## MVP version criteria

- [ ] A PBI marked `mvp-v1` must satisfy all the above before the Assignment 3 submission
- [ ] A PBI marked `mvp-v2` or later does not need to be Done for the current submission,
      but if started, partial work must not break the existing MVP v1 increment

---

## Out of scope for "Done"

The following are **not** required for a PBI to be marked Done, unless the issue explicitly
states otherwise:

- Production-grade error monitoring/alerting
- Full automated end-to-end test coverage
- Performance optimisation beyond the stated latency targets (e.g. US-03's 5s LLM target)

---

*This Definition of Done applies from Assignment 3 onward and may be revised by the team
as the project matures. Any revision must be reflected here and communicated to the whole team.*
