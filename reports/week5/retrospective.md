# Retrospective — Sprint 2 (Week 5)

## Format

Start / Stop / Continue

## Start

- Writing integration tests before merging features, not as a separate sprint task
- ADRs at decision time, not retrospectively — we wrote ADR-003 and ADR-004 after the fact
- Including CI status screenshot in every sprint report

## Stop

- Merging directly to `main` for "small" fixes — even small fixes should go through MR review
- Leaving `.env.example` out of sync with new env vars

## Continue

- Customer UAT sessions with live product access — Mark's direct testing found bugs faster than internal review
- Trunk-based development with short-lived feature branches
- Maintaining CHANGELOG.md as a living document — easy to reference for reports and releases

## Action items

| Item | Owner | Target |
|------|-------|--------|
| Enforce MR-only merges even for hotfixes | Nikita | Sprint 3 start |
| Keep `.env.example` updated on every PR that adds a new env var | All | Sprint 3 |
| Write ADRs at decision time; add ADR creation to DoD | Matvey | Sprint 3 |
