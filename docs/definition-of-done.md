# Definition of Done — AromaType

This document defines the team's shared minimum completion standard. A Product Backlog
Item (PBI) may be marked **Done** only when all applicable criteria below are satisfied.

---

## General criteria (all PBIs)

A PBI is Done when:

- [x] Code is implemented and merged into the default branch via an approved Merge Request
- [x] The MR is linked to its issue (`Closes #N`) and the issue is closed automatically on merge
- [x] The branch follows the naming convention `<issue-number>-short-description`
- [x] At least one team member other than the author has reviewed and approved the MR
- [x] All acceptance criteria listed on the issue are verified and checked off
- [x] Verification evidence (manual test result, screenshot, or test output) is recorded in the MR
- [x] No secrets, credentials, or `.env` files are committed
- [x] `CHANGELOG.md` is updated if the change is user-visible
- [x] The change does not break the existing smoke-check scenario for MVP v0/v1

## Additional criteria for user-facing PBIs (frontend / UI)

- [x] Verified on a real Telegram client for TMA changes (local browser testing is not sufficient)
- [x] No console errors in the browser DevTools
- [x] UI matches the approved Figma design or an agreed deviation is documented in the issue
- [x] Unit tests added or updated for any new or changed components in `src/components/` or `src/web/components/`
- [x] `pnpm run test` passes locally (all tests green)
- [x] CI `unit-tests` job passes on the MR branch

## Additional criteria for backend PBIs

- [x] Endpoint manually tested with at least one success case and one error case
- [x] Input validation in place for required fields
- [x] Unit tests written or updated for the changed module
- [x] Critical modules (`internal/transport/http`, `internal/infrastructure/auth`, `internal/infrastructure/telegram`, `internal/usecase`) maintain at least 30% automated line coverage — see [docs/testing.md](testing.md) for current per-module status
- [x] All existing tests pass (`go test ./internal/...` returns no FAIL)
- [x] CI pipeline passes on the default branch

## Automated quality gates (from Assignment 4 onward)

All PBIs must pass these gates before merge:

- [x] **Backend unit tests**: `go test ./internal/... -v` — all tests pass
- [x] **Backend coverage**: critical modules each ≥ 30% line coverage, with one documented exception tracked in [docs/testing.md](testing.md)
- [x] **Frontend unit tests**: `pnpm run test` — all tests pass (Vitest, jsdom)
- [x] **Frontend coverage**: critical modules (`SurveyCard`, `PerfumeCard`, `AromaTypeSurvey`, `AromaTypeResult`) each ≥ 30% line coverage
- [x] **CI pipeline**: `unit-tests`, `go-tests`, `go-staticcheck`, and `lychee-check` jobs pass on the MR branch
- [x] **Type check**: `pnpm run type-check` (or `tsc --noEmit`) passes with no errors
- [x] **Build**: `pnpm run build` and `go build ./...` succeed

These gates are maintained project assets and must not be bypassed or disabled in later Sprints.

## Additional criteria starting Assignment 5 — architecture documentation

- [x] If the change introduces a new significant component, alters a major data/control
      flow, or changes the deployment topology, the relevant architecture view
      (`docs/architecture/static-view/`, `dynamic-view/`, or `deployment-view/`) is
      updated in the same MR or a directly linked follow-up MR
- [x] If the change reflects a significant architectural decision (technology choice,
      auth mechanism, integration pattern), a new or updated ADR is added under
      `docs/architecture/adr/` and linked from the relevant quality requirement(s) in
      `docs/quality-requirements.md`
- [x] A PBI that changes architecture but ships without an updated view or ADR must
      state explicitly in the issue why documentation was not required for that change

This criterion does not apply retroactively to PBIs merged before Assignment 5; it is
checked at review time going forward.

## Additional criteria for a user story (parent PBI)

A user story (e.g. US-14) is Done only when:

- [x] All of its decomposed supporting PBIs (e.g. US-14.1, US-14.2, US-14.3) are Done
- [x] The end-to-end flow described in the user story statement works as a whole, not just
      in isolated pieces
- [x] The story's own acceptance criteria (not just its sub-tasks' AC) are verified

## MVP version criteria

- [x] A PBI marked `mvp-v1` must satisfy all the above before the Assignment 3 submission
- [x] A PBI marked `mvp-v2` must satisfy all the above before the Assignment 5 submission
- [x] A PBI marked `mvp-v3` or later does not need to be Done for the current submission,
      but if started, partial work must not break the existing MVP v2 increment

---

## Out of scope for "Done"

The following are **not** required for a PBI to be marked Done, unless the issue explicitly
states otherwise:

- Production-grade error monitoring/alerting
- Full automated end-to-end test coverage
- Performance optimisation beyond the stated latency targets (e.g. QR-01's 200ms p95 target)
- Automated browser-level scroll-restoration tests (verified manually per PR checklist
  instead — see [docs/testing.md](testing.md) for the manual verification note)

---

*This Definition of Done applies from Assignment 3 onward and has been revised for
Assignment 5 to add architecture documentation requirements. Any further revision must
be reflected here and communicated to the whole team.*