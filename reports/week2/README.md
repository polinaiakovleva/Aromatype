# AromaType — Week 2 Report

**Project:** AromaType — personalised fragrance recommendation Telegram Mini App + web shop
**Team:** Team 7, Software Project, Innopolis University
**License:** [MIT](../../LICENSE)

---

## Table of contents

- [AromaType — Week 2 Report](#aromatype--week-2-report)
  - [Table of contents](#table-of-contents)
  - [User Stories](#user-stories)
  - [Prototype and Interface Artifacts](#prototype-and-interface-artifacts)
    - [Prototype screenshots](#prototype-screenshots)
  - [MVP v0](#mvp-v0)
    - [MVP v0 screenshot](#mvp-v0-screenshot)
  - [Repository Process](#repository-process)
    - [PR/MR workflow](#prmr-workflow)
    - [Lychee link checking](#lychee-link-checking)
  - [Customer Meeting](#customer-meeting)
  - [Analysis](#analysis)
  - [LLM Report](#llm-report)
  - [Coverage](#coverage)
    - [Prototype coverage](#prototype-coverage)
    - [MVP v0 coverage](#mvp-v0-coverage)

---

## User Stories

→ [`reports/week2/user-stories.md`](./user-stories.md)

20 active user stories across four MoSCoW categories (TMA + web shop components), plus 1 removed story (US-12).

**Initial proposed MVP v1 scope:** US-01, US-02, US-03, US-04, US-05

---

## Prototype and Interface Artifacts

| Artifact | Link |
|----------|------|
| Figma interactive prototype | [View prototype](https://www.figma.com/deck/UBJ8fZfuRRGrLUgQ451sFI/Untitled?node-id=5-157) |

### Prototype screenshots

![Survey welcome screen](./screens/telegram-cloud-photo-size-2-5294505756466026761-y.jpg)
![Survey question screen](./screens/prototype-question.jpg)
![Recommendation results screen](./screens/prototype-results.jpg)

---

## MVP v0

→ [`reports/week2/mvp-v0-report.md`](./mvp-v0-report.md)

| Artifact | Link |
|----------|------|
| Telegram bot | [@aromatype_bot](https://t.me/aromatype_bot) |
| Deployed application | http://10.93.26.174 |
| Backend health endpoint | http://10.93.26.174/health |
| Public video demonstration | [Watch demo](https://drive.google.com/file/d/1Z1aVMugoMslzzq8cJ1yrDlWhoGnDSI7A/view?usp=sharing) |
| Local setup instructions | [Root README.md](../../README.md) |
| Smoke-check scenario | [mvp-v0-report.md](./mvp-v0-report.md#repeatable-smoke-check-scenario) |

### MVP v0 screenshot

![MVP v0 running in Telegram](./screens/telegram-cloud-photo-size-2-5294505756466026761-y.jpg)

---

## Repository Process

### PR/MR workflow

Minimal MR template: [`.gitlab/merge_request_templates/Default.md`](../../.gitlab/merge_request_templates/Default.md)

Example reviewed MRs from Week 2:

| MR | Title | Reviewer |
|----|-------|---------|
| [!6](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/merge_requests/6) | Fix backend | @n.ionov |

![Example reviewed MR](./screens/pr-example.png)

### Lychee link checking

Lychee CI configuration: [`.gitlab-ci.yml`](../../.gitlab-ci.yml)

The Lychee `lychee-check` job runs automatically on every push to the default branch. The latest run result is always visible at:
[CI/CD Pipelines — main branch](https://gitlab.pg.innopolis.university/n.ionov/aromatype/-/pipelines?ref=main)

**Excluded links and manual verification:**

| Excluded URL pattern | Reason for exclusion | Manually verified |
|----------------------|----------------------|------------------|
| `http://10.93.26.174` | University internal network — not reachable by Lychee's external checker, but accessible to TA on campus | ✅ Yes — `/health` returns `{"status":"ok"}` |
| `https://t.me/` | Telegram bot links always return a redirect that Lychee treats as an error; link is valid and functional | ✅ Yes — @aromatype_bot opens correctly in Telegram |
| `https://drive.google.com` | Google Drive requires authentication to return 200; unauthenticated requests return 403 regardless of link validity | ✅ Yes — video and recording links open correctly when logged in |
| `https://www.figma.com` | Figma requires authentication; unauthenticated requests return 403 regardless of link validity | ✅ Yes — prototype opens correctly when logged in |
| `https://gitlab.pg.innopolis.university` | The university GitLab instance requires authentication for API-level link checking; all internal links were manually verified | ✅ Yes — all repository, MR, and pipeline links resolve correctly |

---

## Customer Meeting

| Document | Link |
|----------|------|
| Meeting summary | [`customer-meeting-summary.md`](./customer-meeting-summary.md) |
| Meeting transcript | [`customer-meeting-transcript.md`](./customer-meeting-transcript.md) |

**Customer approvals obtained (11 June 2026, on recording):**
- [x] User stories as documented — 11.06.2026
- [x] MoSCoW priorities — 11.06.2026
- [x] Initial proposed MVP v1 scope (US-01–US-05) — 11.06.2026
- [x] Final updated user stories and priorities — 11.06.2026

**MIT licence consent:** Verbal confirmation by @pavorkmert on recording, 11.06.2026.

---

## Analysis

→ [`reports/week2/analysis.md`](./analysis.md)

---

## LLM Report

→ [`reports/week2/llm-report.md`](./llm-report.md)

---

## Coverage

### Prototype coverage

| Story ID | Title | Prototype screens |
|----------|-------|-----------------|
| US-01 | Launch app from Telegram bot | Bot entry → App loading screen |
| US-02 | Complete lifestyle survey | Welcome → Survey questions → Submit |
| US-03 | Generate scent profile via LLM | Loading/processing screen |
| US-04 | Receive fragrance recommendations | Results screen (3 recommendation cards) |
| US-05 | Read plain-language explanation | Card detail screen with explanation |

### MVP v0 coverage

| Story ID | What MVP v0 contributes |
|----------|------------------------|
| US-01 | Bot registered as @aromatype_bot; TMA entry point working |
| US-02 | Frontend scaffold with welcome screen and navigation |
| US-03 | OpenRouter + GPT-4o mini connected; live scent profile generation |
| US-04 | `/recommend` endpoint returns LLM-generated recommendation payload |
| US-05 | LLM prompt includes plain-language explanation instruction |

Full MVP v0 description: [`mvp-v0-report.md`](./mvp-v0-report.md)
