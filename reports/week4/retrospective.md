# Sprint 2 Retrospective — AromaType

## What went well

1. **Customer feedback was actioned quickly.** All UI fixes identified during the Sprint 1
   Review (duplicate retake button, mismatched blue button, grey "Go to Shop" button) were
   implemented and merged within Sprint 2. The seamless TMA → web shop auth — the most
   complex feedback item — was also completed this Sprint.

2. **UAT combined with Sprint Review in one session worked well.** Having Mark execute
   the UAT scenarios himself during the review meeting was efficient and produced more
   honest results than a guided demo would have. One bug (cart persisting after logout)
   was caught this way that developer testing had missed.

3. **Quality requirement tests are grounded in real behaviour.** Rather than writing
   abstract quality tests, the team wrote QRTs against actual endpoints (latency, auth
   rejection, health check). This makes the tests meaningful rather than checkbox items,
   and they will continue to provide value as the product evolves.

## What did not go well

1. **CI was initially blocked by Docker Hub rate limits mid-Sprint.** The university
   runner's `allowed_pull_policies: [always]` setting caused failures on node and golang
   images. Several workarounds failed (AWS ECR, pull_policy override) before the TA
   pointed us to the university's Harbor proxy registry, which resolved the issue.
   The lesson: ask the TA earlier when hitting infrastructure blockers.

2. **Checkout stub (US-20) was not delivered.** UI fixes and quality work consumed more
   Sprint capacity than estimated, and US-20 was deprioritised. It remains the top
   undelivered item for Sprint 3.

3. **Survey methodology gap was discovered late.** Mark's feedback about the lack of
   scientific grounding in the survey questions was significant — it affects the core
   value proposition of the product. This should have been validated earlier in the
   project rather than discovered at Sprint Review.

## What changed compared to Sprint 1 retrospective

From Sprint 1 retrospective, the team committed to:

1. **Re-estimate parent stories after decomposition** — applied in Sprint 2 planning;
   Sprint 2 PBIs were estimated at the task level rather than inheriting pre-decomposition
   parent estimates.

2. **Review MVP version labels at end of Sprint** — done; `docs/roadmap.md` and
   `docs/user-stories.md` were updated to reflect Sprint 2 actual delivery before submission.

## Action points for Sprint 3

1. **Start with Harbor proxy from the beginning.** The university Harbor proxy
   (harbor.pg.innopolis.university) is the correct registry for CI images. Document
   this in the project README so future Sprints don't repeat the same debugging cycle.

2. **Prioritise survey methodology research early in Sprint 3.** Do not leave this
   until the next Sprint Review. Research Mark's reference bot methodology and
   redesign questions before implementing US-20.