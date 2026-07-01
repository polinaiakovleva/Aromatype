# AromaType — Development Process

This document describes the team's actual development workflow, branching strategy,
configuration management, and release process. It is a maintained asset — update it
when the workflow changes.

---

## 22.1 Git Workflow

### Branch strategy

| Branch type | Naming | Rule |
|---|---|---|
| Default | `main` | Protected. Direct pushes blocked. All changes via Merge Request. |
| Feature | `feature/<short-name>` or descriptive (e.g. `integrationTests`) | One feature or PBI per branch. |
| Fix | `fix/<short-name>` | Bug fixes and hotfixes. |
| Docs / ADR | `docs/<short-name>` or included in the feature branch | Documentation updates. |

### Merge request rules

- MR must reference a GitLab issue (`Closes #N` or `Related to #N`)
- Reviewer must be a different team member from the implementer
- Acceptance criteria from the issue must be verified before merge
- CI pipeline (unit tests + integration tests) must pass before merge is allowed
- Squash merges permitted; linear history preferred

### Git flow diagram

```mermaid
gitGraph
   commit id: "init"
   branch feature/web-shop
   checkout feature/web-shop
   commit id: "web auth handler"
   commit id: "order handler"
   checkout main
   merge feature/web-shop id: "Merge web-shop"
   branch fix/null-scan
   checkout fix/null-scan
   commit id: "fix nullable columns"
   checkout main
   merge fix/null-scan id: "Merge fix"
   branch integrationTests
   checkout integrationTests
   commit id: "add integration tests"
   checkout main
   merge integrationTests id: "Merge tests"
```

---

## 22.2 Issue-linked Workflow

Every piece of work is tracked in GitLab issues before implementation starts.

### Issue lifecycle

1. **Backlog** — PBI created in GitLab; assigned to a milestone (sprint)
2. **In Progress** — assignee creates a branch and sets the issue to "In Progress"
3. **Review** — MR opened with `Closes #N` in the description; assigned to a reviewer
4. **Done** — MR merged; issue auto-closes; acceptance criteria verified by the reviewer

### Acceptance criteria verification

The reviewer checks:
- All AC items from the issue description are met
- CI pipeline is green (unit tests + integration tests)
- No regressions in related endpoints (manual smoke or CI coverage)
- Documentation updated if behaviour changed

---

## 22.3 Configuration Management

### Secrets and environment variables

| Rule | Detail |
|---|---|
| Secrets in `.env` only | Never committed to the repository |
| `.env.example` is committed | Lists all required variables with descriptions; no actual values |
| `APP_HOST` (server IP) in `.env` only | Never appears in source files |
| CI secrets | Injected via GitLab CI/CD variables; never written to files in pipelines |

### Required environment variables

See `.env.example` at the repository root for the full list. Key variables:

| Variable | Required | Description |
|---|---|---|
| `DATABASE_URL` | Yes | PostgreSQL connection string |
| `TELEGRAM_BOT_TOKEN` | Yes | Bot token from @BotFather |
| `JWT_SECRET` | Yes | 32+ char random string; fatal at startup if empty |
| `ADMIN_TOKEN` | Yes | Bearer token for admin endpoints |
| `WEB_ORIGIN` | No | Production web origin for CORS; warn if empty |
| `APP_HOST` | No | Server IP (used in deploy scripts only; never in source) |

### Infrastructure-as-code

- `docker-compose.yml` — local development stack (Caddy + Go + Postgres)
- `prod-compose.yml` — production stack (same services, different volume mounts)
- `Caddyfile` — Caddy reverse-proxy configuration (no secrets)
- `Dockerfile` — multi-stage Go build; scratch image for minimal attack surface

---

## 22.4 Release Process

### Versioning

SemVer (`MAJOR.MINOR.PATCH`) with `v` prefix on tags (e.g. `v0.2.0`).

| Version type | When to use |
|---|---|
| PATCH (`x.x.N`) | Bug fixes with no new features |
| MINOR (`x.N.0`) | New features, backwards-compatible |
| MAJOR (`N.0.0`) | Breaking changes or major product pivots |

### Release steps

1. Merge all sprint MRs to `main`; CI must be green
2. Update `CHANGELOG.md`: move `[Unreleased]` entries to a new dated section `[x.y.z] — YYYY-MM-DD`
3. Commit the changelog update on `main`
4. Create a Git tag: `git tag -a vX.Y.Z -m "Release vX.Y.Z"`
5. Push the tag: `git push origin vX.Y.Z`
6. Create a GitLab release entry with:
   - Link to the CHANGELOG section
   - Link to the demo video (Sprint Review recording or Yandex Disk link)
   - Deployment instructions or notes
7. Deploy to the university VM: `./deploy.sh` (pulls new image, restarts containers)
8. Verify health: `curl https://<domain>/api/v1/health` returns `200`

### Deployment

The `deploy.sh` script:
- SSHes to the production VM (IP from `.env` / CI variable `APP_HOST`)
- Pulls the latest `main` branch
- Runs `docker compose -f prod-compose.yml up -d --build`
- Verifies the health endpoint returns 200 before exit

No manual file editing on the server. All configuration is in environment variables
loaded at container start from the `.env` file on the VM.
