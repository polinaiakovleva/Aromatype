# Sprint 3 Retrospective — AromaType

## What went well

1. **Root-cause debugging discipline paid off repeatedly.** The "always Reactor" bug,
   the catalogue black-screen/scroll-reset issue, and the English-text-in-Russian-
   description bug were all traced to their actual source (key/value mismatches, a
   remounting component losing state, an uncapitalised-but-untranslated type name)
   rather than patched at the symptom level. This kept fixes small and durable instead
   of stacking workarounds.

2. **Recognising when documentation itself is wrong, not just outdated.** During the
   architecture review, the team identified that the dynamic view diagram had become
   architecturally misleading (showing the LLM as the classifier) rather than simply
   incomplete, and split it into a correctly-titled legacy flow and a new flow instead
   of silently patching over the discrepancy.

3. **Reused existing infrastructure instead of duplicating it.** Gender filtering,
   catalogue match markers, and the aroma type recommendation logic all extended the
   existing `perfume_families.go` matching core rather than introducing parallel
   logic — one filtering function serving three consumers.

## What did not go well

1. **The Sprint Review with the customer could not be held for the second Sprint in a
   row.** MVP v2 — including the methodology the customer specifically asked for — has
   no customer confirmation yet, only team-verified UAT results.

2. **ADRs were written retroactively** for decisions made in earlier Sprints (backend
   framework, auth mechanism, LLM provider), which took longer and captured less
   precise reasoning than writing them at the time the decisions were actually made.

3. **A known infrastructure issue (dev/prod `docker-compose` network divergence) was
   patched manually and left uncommitted**, rather than being fixed in the tracked
   configuration — it will resurface on the next container addition or environment
   rebuild if not addressed directly.

## What the team changed based on the previous Sprint Retrospective, and what results were observed

From the Sprint 2 retrospective, the team committed to:

1. **Re-estimate parent stories after decomposition** — applied in Sprint 3 planning;
   task-level Story Points were used directly rather than inherited from
   pre-decomposition parent estimates.

2. **Review MVP version labels at end of Sprint** — done; `docs/roadmap.md` was updated
   to reflect Sprint 3's actual MVP v2 delivery before this submission, rather than
   needing a correction pass afterward as happened in Assignment 3.

3. **Document the Harbor proxy registry from the start** — applied; new CI jobs added
   this Sprint used `harbor.pg.innopolis.university/docker-hub-cache/` images from the
   outset instead of repeating the Docker Hub rate-limit debugging cycle from
   Assignment 4.

## Action points

1. **Propose the Sprint Review date in the first half of the Sprint**, not near the
   assignment deadline, so a missed slot still leaves room to reschedule and complete
   customer-executed UAT before submission — this is now the second consecutive Sprint
   this has failed, and the pattern needs to be broken directly rather than repeated.

2. **Write ADRs at decision time**, not retroactively — when the team makes a
   significant architectural choice during implementation, open the ADR file in the
   same Sprint, even as a short draft, rather than reconstructing the reasoning later
   during a documentation-focused assignment.

3. **Record Story Points on every issue at creation time**, not just for the largest
   features — this Sprint's total had to be reconstructed retroactively because several
   issues (especially Course Tasks and documentation PBIs) were created without an
   estimate, making Sprint capacity tracking unreliable in real time.
