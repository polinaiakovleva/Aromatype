# LLM Usage Report — Week 6

## Overview

AI/LLM tools were used this Sprint in a supporting role — for planning, structuring
documentation, and reviewing/verifying completed work. All implementation decisions,
code, customer communication, and the transition planning itself were done by the
team directly.

---

## Tools used

| Tool | Purpose |
|------|---------|
| Claude (Anthropic) | Planning support, documentation structuring, reviewing/verifying debugging findings |

---

## Usage by activity

### Trial release and customer-facing documentation (Part 2, 3, 4)

`docs/customer-handover.md`, `CONTRIBUTING.md`, and `AGENTS.md` were written by the
team based on the project's actual state and the team's actual workflow. Claude
assisted with structuring these documents into the required sections.

### Sprint Review preparation and meeting

The meeting itself, the demo, and all discussion with the customer were conducted
directly by the team. Claude was used afterward to help clean up and structure the
raw meeting transcript into the required report format.

### Bug fixes (payment flow, TMA routing, LLM language regression)

All debugging, diagnosis, and fixes for the payment navigation bug, the TMA/shop
mode-persistence conflict, and the LLM English-language regression were done by the
team. Claude was used to help organize the diagnostic steps into an ordered checklist
and to review the team's reported root causes for completeness before considering
each issue resolved.

### Report writing (Parts 11, 12)

`reflection.md` and `retrospective.md` were written by the team; Claude assisted with
structuring these documents. All findings, validated/rejected assumptions, and action
points reflect actual Sprint 4 events and team decisions.

---

## What was not AI-generated

- All Sprint 4 scope and prioritisation decisions
- All code — payment provider interface, checkout validation, routing/mode-persistence
  fixes, bot welcome flow
- The customer meeting itself and all decisions made during it (handover mechanism,
  API key/domain requests, next meeting scheduling)
- The debugging process and root-cause findings for all bugs fixed this Sprint
- Content of `docs/customer-handover.md`, `CONTRIBUTING.md`, `AGENTS.md`
- Final review and acceptance of all completed work before merge

---

## Reflection

As in previous weeks, AI tools were used for structuring and reviewing rather than
producing the substantive work. The team continues to do the core technical and
customer-facing work directly.