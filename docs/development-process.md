# Development Process — AromaType

This document describes how the team develops, reviews, and releases AromaType. It
also serves as the maintained configuration-management reference — branch naming,
merge workflow, and release conventions described here reflect actual team practice
and must be kept current if the workflow changes.

---

## Git workflow

Every change starts from an issue and ends in a reviewed, merged Merge Request on
the protected default branch (`main`).

### Branch naming

Branches are named `<issue-number>-short-description`, where `<issue-number>` is the
GitLab-assigned issue number (not the stable user-story ID).

```
git checkout -b 41-deployment-diagram
git checkout -b 50-adr-telegram-auth
```

### Merge Request process

1. Open an MR from the feature branch targeting `main`.
2. MR description includes `Closes #N` to link and auto-close the issue on merge.
3. MR uses the extended MR template (acceptance criteria checklist, CI checklist).
4. A team member other than the author reviews and approves.
5. All required CI checks (`build`, `unit-tests`, `frontend-tests`, `go-tests`,
   `go-staticcheck`, `lychee-check`) must pass before merge.
6. Merge into `main` using a merge commit (not squash/rebase), preserving branch history.

### Releases

Releases are tagged with SemVer (`vX.Y.Z`) on `main`, mapped to a Sprint milestone and
an MVP version. `CHANGELOG.md` is updated by moving entries from `[Unreleased]` into a
dated version section at release time.

---

## Git workflow diagram

The diagram below illustrates a representative sequence from Sprint 2/3: feature
branches created from issues, reviewed via MR, and merged into `main`, with a release
tag cut after a batch of Sprint work is merged.

```mermaid
gitGraph
    commit id: "Sprint 2 start"
    branch 41-deployment-diagram
    checkout 41-deployment-diagram
    commit id: "Add deployment PlantUML"
    commit id: "Update architecture README"
    checkout main
    merge 41-deployment-diagram id: "MR !41 reviewed & merged"

    branch 50-adr-telegram-auth
    checkout 50-adr-telegram-auth
    commit id: "Add ADR-002"
    commit id: "Link QR-03 to ADR"
    checkout main
    merge 50-adr-telegram-auth id: "MR !50 reviewed & merged"

    branch 27-cart-logout-bug
    checkout 27-cart-logout-bug
    commit id: "Fix cart session scope"
    checkout main
    merge 27-cart-logout-bug id: "MR !52 reviewed & merged"

    commit id: "Update CHANGELOG"
    tag "v1.1.0"
```

### What this diagram shows

Each feature branch corresponds to exactly one GitLab issue (e.g. `41-deployment-diagram`
for issue #41). Branches are short-lived — created, reviewed, and merged within the same
Sprint. A release tag (`v1.1.0`) is cut after a batch of related Sprint work has been
merged into `main`, not after every individual MR. This matches how the team actually
works: `main` stays deployable at all times, and releases are deliberate checkpoints
tied to Sprint milestones rather than continuous automatic tagging.

---

## Configuration management

- **Environment variables:** stored in `.env` files (never committed); `.env.example`
  files document required variables without real values.
- **Secrets:** bot tokens, database credentials, and API keys (OpenRouter) are never
  committed. CI-required secrets are stored as GitLab CI/CD variables.
- **Dependency versions:** pinned via `go.mod`/`go.sum` (backend) and `package.json`/
  `pnpm-lock.yaml` (frontend) to ensure reproducible builds across environments.
- **CI configuration:** `.gitlab-ci.yml` uses the university Harbor proxy registry
  (`harbor.pg.innopolis.university/docker-hub-cache/`) for base images to avoid Docker
  Hub rate limits on the shared runner.

---

## Related documentation

- [Hosted documentation site](http://aromatype-86047c.pages.pg.innopolis.university)
- [Definition of Done](./definition-of-done.md)
- [Architecture documentation](./architecture/README.md)
- [Roadmap](./roadmap.md)
