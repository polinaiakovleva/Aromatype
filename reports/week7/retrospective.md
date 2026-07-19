# Sprint 5 Retrospective — AromaType

## What went well

1. **Final customer confirmation was fast and unconditional.** Because concerns had
   already been surfaced and addressed incrementally across the Sprint 3 and Sprint
   4 reviews, the final call with Mark was brief and resulted in explicit,
   unconditional confirmation — a clear improvement over the uncertainty in earlier
   Sprints' customer engagement.

2. **The team correctly avoided overstating unresolved dependencies.** When the
   domain connection attempt failed because of an external DNS/routing issue on the
   customer's side, the team did not force a workaround or misrepresent the state —
   the working configuration was left in place and the blocker was escalated to
   Misha directly, with a clear technical explanation of what was needed.

3. **Security issue caught and acted on immediately.** A plaintext password
   exposure during debugging was flagged the moment it was noticed, and treated as
   a real action item (rotation, SSH key setup) rather than an afterthought.

## What did not go well

1. **The domain and possibly the bot-ownership transfer may not be fully resolved
   by submission**, since both depend on external action from the customer's side
   (Misha's DNS/infrastructure configuration, and an explicit decision on bot
   ownership that wasn't finalized in the last call).

2. **A production credential was exposed in plaintext** during a debugging session
   — while caught and addressed, it shouldn't have happened, and reflects the risk
   of moving quickly on infrastructure work under time pressure.

## What the team changed based on the previous Sprint Retrospective, and what results were observed

From the Sprint 4 retrospective, the team committed to:

1. **Raise bot ownership transfer explicitly with Mark** at the Week 7 meeting —
   partially applied: it was raised in earlier communication, but the final
   confirmation call was brief and focused on the single remaining item (repository
   access), so bot ownership was not explicitly re-confirmed as resolved. This
   remains an open item rather than a fully closed loop.

2. **Treat real-device/real-Telegram verification as standard practice** for
   TMA-navigation-related changes — not applicable this Sprint, since no
   navigation-related code changes were made; the practice remains in place in
   `AGENTS.md` for future work.

## Action points

1. **Explicitly confirm bot ownership status in writing** (e.g. a follow-up message
   to Mark) rather than leaving it as an assumed-resolved item, since the final call
   did not explicitly re-address it.

2. **Establish a stricter practice around credentials during live debugging
   sessions** — avoid pasting secrets directly into chat/session logs even under
   time pressure; prefer secure credential-sharing methods or immediate rotation
   as a matter of course, not just after the fact.