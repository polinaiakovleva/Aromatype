# LLM Usage Report — Week 5

## Overview

AI/LLM tools were used this Sprint in a supporting role — for planning, structuring
tasks, drafting documentation, and reviewing/verifying work. All implementation
decisions, code, architecture, and product work were done by the team itself.

---

## Tools used

| Tool | Purpose |
|------|---------|
| Claude (Anthropic) | Planning and task breakdown, drafting prompts used internally, documentation structuring, reviewing/verifying completed work |

---

## Usage by activity

### Aroma Type System v2 redesign (Part 1, 2, 7)

The redesign from LLM-based classification to deterministic scoring was planned by the
team. Claude was used to help structure the plan into clear, ordered tasks and to
review completed work against the plan — checking test coverage, build status, and
whether acceptance criteria were met. The scoring logic, LLM explainer, database
schema, API endpoints, bot flow, recommendations, and gender filtering were all
designed and implemented by the team.

### Bug fixes

Bugs (the "always Reactor" classification issue, the catalogue black-screen/scroll-
reset issue, and residual English text in Russian descriptions) were investigated and
fixed by the team. Claude was used to help organise the diagnostic steps and review the
reported root causes and fixes for completeness before considering each issue closed.

### Architecture documentation (Part 4, 5)

The static, dynamic, and deployment views and the ADRs were authored by the team based
on the actual system design. Claude assisted in reviewing whether the diagrams still
matched the system after the Aroma Type System redesign, which helped confirm that the
dynamic view needed a structural update (splitting legacy and new flows) rather than an
incremental patch.

### Development process documentation (Part 3)

`docs/development-process.md`, including the Mermaid gitGraph diagram, was drafted by
the team describing the actual branch/MR/review workflow used in the repository.
Claude assisted with structuring the document.

### Hosted documentation site (Part 11)

The team set up and debugged the hosted documentation site (GitLab Pages with
Docsify). Claude was used to help review a CI configuration issue during setup.

### Report writing (Parts 9, 10, 12)

`reports/week5/sprint-review-summary.md`, `reflection.md`, and `retrospective.md` were
written by the team; Claude assisted with structuring these documents. All findings,
validated/rejected assumptions, and action points reflect actual Sprint 3 events and
team decisions.

---

## What was not AI-generated

- All Sprint 3 scope and prioritisation decisions
- All code — scoring logic, API endpoints, frontend components, bug fixes, tests
- The aroma-type research and classification methodology (from the team's own research
  brief, `aroma_type_research.pdf`)
- All architecture and design decisions (deterministic scoring vs. LLM classification,
  diagram structure, ADR content)
- Final review and acceptance of all completed work before merge
- Customer communication and Sprint Review scheduling
- Colour palette and design decisions for the aroma-type UI

---

## Reflection

This Sprint, AI tools were used mainly for planning support and for reviewing/verifying
that completed work matched what was intended — not for producing the underlying
implementation or architectural decisions themselves. The team did the core technical
work directly.