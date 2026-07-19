# Week 7 Reflection — AromaType

## Learning points

### Follow-up maintenance vs. new feature work

Sprint 5 looked very different from earlier Sprints — almost no code changes, and
instead a focus on closing external dependencies (domain, API key, repository
access) and confirming the transition with the customer. This was a useful contrast
to the earlier, code-heavy Sprints: a Sprint's value isn't measured by lines of code
or commit count, but by whether it moves the project meaningfully toward its actual
goal — in this case, a completed handover.

### External dependencies are harder to control than internal ones

The domain connection depended entirely on Misha (the customer's technical contact)
correctly configuring DNS and port forwarding on infrastructure the team has no
access to. An early attempt surfaced a diagnosable issue (an A-record still pointing
to an internal, non-routable IP) that required waiting on an external party to
resolve rather than being something the team could fix directly. Once Misha
completed the DNS/port configuration, the team connected the production domain
successfully. This is a different kind of risk than the debugging work in earlier
Sprints, where the team always had full control over the fix.

### Final customer confirmation

Getting Mark's explicit, unconditional confirmation ("that's it, the work is
complete") was noticeably easier than in earlier Sprints, because the team had
already surfaced and addressed his concerns incrementally (Sprint 3 and Sprint 4
reviews) rather than saving everything for one final conversation. The lesson from
Sprint 2/3's missed reviews — propose meetings early — continued to pay off here.

### Security hygiene under time pressure

A production root password was pasted in plaintext during a debugging session this
Sprint. It was caught and flagged for rotation, but it's a reminder that
moving quickly on infrastructure work (especially near a deadline) can lead to
shortcuts that wouldn't happen with more time. Rotating credentials and moving to
SSH key authentication was treated as a Sprint 5 task rather than deferred.

---

## Validated assumptions

| Assumption | Source | Status |
|------------|--------|--------|
| Getting the domain connected would be a quick configuration change on the team's side | Attempted domain switch on 12 July | ❌ Rejected initially — blocked on the customer's DNS/port-forwarding configuration; resolved once Misha completed that configuration |
| Mark would require another full walkthrough before final sign-off | Final confirmation call, 15 July | ❌ Rejected — the confirmation was brief and unconditional, because earlier Sprints had already addressed his concerns incrementally |
| The customer confirmation would be conditional on new feature work | Final call outcome | ❌ Rejected — Mark scoped remaining work down to a single administrative action (repository access transfer), not product changes |
| Proposing Sprint Reviews early in the Sprint (a change made after Sprint 2/3) would keep paying off | Sprint 4 and Sprint 5 reviews both held on schedule | ✅ Confirmed |

---

## Friction and gaps

- **Domain connection initially depended entirely on external configuration** from
  the customer's technical contact (Misha) — this was resolved before submission,
  but it highlighted a real dependency the team had no direct control over.
- **Telegram bot ownership transfer** was not explicitly finalized in the last call —
  the team remains available to complete it, but it is not confirmed as done.
- **A root password was exposed in plaintext** during debugging this Sprint;
  rotation and a move to SSH key authentication were scoped as a Sprint 5 task.
- **`internal/transport/http` coverage remains at 29.2%**, carried over from
  Assignment 4 as a documented, non-blocking exception.

---

## Planned response

| Finding | Planned action | Affected artifacts |
|---------|---------------|-------------------|
| Domain dependent on customer infrastructure | Resolved — production domain connected and documented as final in `docs/customer-handover.md` | `docs/customer-handover.md` |
| Bot ownership transfer unconfirmed | State explicitly as an open item the team remains available for, rather than implying it's done | `docs/customer-handover.md` |
| Root password exposure | Complete password rotation / SSH key setup as a tracked Sprint 5 issue | Production server access configuration |
| transport/http coverage gap | Note as a carried-over, non-blocking exception in final documentation; no further course-time work planned for it | `docs/testing.md`, `docs/roadmap.md` |