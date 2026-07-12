# Sprint 4 Retrospective — AromaType

## What went well

1. **Letting the customer drive the demo produced sharper feedback.** Rather than a
   scripted walkthrough, Mark explored the survey, catalogue, and checkout himself.
   This surfaced two concrete, actionable issues (checkout validation, search scope)
   that a guided demo likely would have glossed over.

2. **The handover documentation review clarified the transition mechanism early.**
   Walking Mark through `docs/customer-handover.md` live led directly to a concrete
   decision (adding Misha as repository Owner) rather than leaving the handover
   mechanism ambiguous until later in the course.

3. **Root-cause debugging discipline held up under a harder problem.** The payment/
   navigation bug took several iterations, but each iteration used real evidence
   (headless browser reproduction, byte-level bundle comparison, debug output visible
   in the actual Telegram client) rather than guessing — this is consistent with the
   team's approach in previous Sprints and paid off once the real root cause (TMA/shop
   mode-persistence conflict) was found.

## What did not go well

1. **The payment/routing bug took multiple rounds to fully resolve**, longer than
   expected. Early fixes addressed real but partial causes (the `window.location.href`
   → `navigate()` change, then a `localStorage` durability issue) without fully
   solving the underlying mode-determination conflict. Tests passing at each stage
   gave false confidence that the problem was solved.

2. **Domain and production LLM API key requests are still pending** from the
   customer's side. This is expected to be resolved in Week 7, but it means Sprint 4
   ends without one of its intended trial-release properties (a real, non-temporary
   access URL).

3. **Bot ownership transfer was not raised concretely** with Mark during this
   Sprint's review — an oversight given it's a required part of the final transition.

## What the team changed based on the previous Sprint Retrospective, and what results were observed

From the Sprint 3 retrospective, the team committed to:

1. **Record Story Points on every issue at creation time** — applied for the 5 new
   issues created from this Sprint's customer feedback; each has an estimate recorded
   at creation rather than reconstructed afterward.

2. **Write ADRs at decision time, not retroactively** — no major new architectural
   decisions were made this Sprint requiring an ADR, so this commitment did not get a
   fresh test, but the team kept it in mind when deciding how to fix the mode-
   persistence bug (documented directly in code comments and `AGENTS.md` rather than
   deferred).

3. **Propose the Sprint Review date early in the Sprint** — applied, and it worked:
   the Sprint 4 Review was successfully held mid-Sprint (10 July) rather than being
   pushed to the deadline, breaking the pattern of missed reviews in Sprints 2 and 3.

## Action points

1. **Raise bot ownership transfer explicitly with Mark** at the confirmed Week 7
   meeting (Monday, 11:00), rather than assuming it will be resolved implicitly
   alongside the domain/API-key handover.

2. **Add real-device/real-Telegram verification as an explicit step** before
   declaring any TMA-navigation-related fix complete, rather than relying on
   automated test results alone — this is now documented in `AGENTS.md` and should be
   treated as a standing practice for the rest of the course.