# Week 6 Reflection — AromaType

## Learning points

### Trial release and customer transition

Presenting the product as a "trial release" rather than a routine Sprint increment
shifted the conversation with Mark noticeably — he engaged with it more as a real
stakeholder deciding on readiness than as a course reviewer giving generic feedback.
The two concrete issues he raised (checkout validation, search limitations) were
found through his own independent exploration of the product during the call, not
through a scripted walkthrough — reinforcing that letting the customer drive the
session surfaces different, often more practical, issues than a guided demo.

### Documentation review with the customer

Walking Mark through `docs/customer-handover.md` directly, rather than just linking
it, prompted an immediate and useful procedural decision: instead of exporting or
duplicating the repository, Mark opted to add Misha as a repository Owner directly.
This is a simpler and more maintainable handover mechanism than we had assumed we'd
need, and it only came up because we demoed the document live rather than assuming
it would be read asynchronously.

### The mini-model question

Mark's pushback on why the team specifically requested the GPT-4o-mini model (rather
than just asking Misha for "an API key") was a useful reminder: default technical
choices made early in a project (cost/simplicity trade-offs) can look like arbitrary
under-scoping to a customer who isn't aware of the reasoning. Going forward, technical
constraints worth defending should be stated explicitly to the customer rather than
left implicit in a request.

### Regression risk in the payment/routing rework

Fixing the payment flow (window.location.href → navigate(), then the TMA mode-
persistence bug) took several iterative rounds before the actual root cause was
isolated. The key lesson reinforced here: unit tests passing does not mean a fix
works in the real Telegram WebView — several of these regressions were only visible
through real-device testing, not through jsdom-based automated tests. This is now
documented explicitly in `AGENTS.md` to prevent future overconfidence in a "tests
pass" result for TMA-navigation-related changes.

---

## Validated assumptions

| Assumption | Source | Status |
|------------|--------|--------|
| The customer would need a full repository export for handover | Sprint 4 planning | ❌ Rejected — Mark chose to add Misha as Owner directly on the existing GitLab repository instead |
| The mock payment provider design (interface + swappable Yookassa implementation) is sufficient for a "ready but not activated" handover state | Customer review of checkout | ✅ Confirmed — Mark tested checkout and raised only a UX validation issue, not a concern about the mock nature of payments |
| Fixing the payment navigation bug via a single targeted patch (navigate() instead of window.location.href) would be sufficient | Sprint 4 debugging | ❌ Rejected — required multiple rounds of diagnosis; the actual root cause was a deeper TMA/shop mode-persistence conflict, not the navigation call itself |
| Automated (jsdom-based) tests would catch TMA-specific navigation regressions | Same debugging process | ❌ Rejected — several regressions were only reproducible in a real Telegram WebView, not in jsdom |
| Customer would want the small/cheap LLM model for cost reasons | Original model selection | ❌ Rejected — Mark explicitly pushed back on this and instructed the team to request a more capable model from Misha |

---

## Friction and gaps

- **Domain and production LLM API key are both still pending** from Misha as of this
  report — this blocks moving off the temporary ngrok redirect and off the personal
  OpenRouter key, and is a hard dependency for full transition completion in Week 7.
- **Checkout input validation** (email/phone) was identified as a gap during the
  customer review and was fixed the same Sprint, shipped in the `[2.1.0]` trial
  release covered by this report.
- **Search limitations** (name/brand only, no note/keyword matching) were flagged by
  Mark as lower priority but remain unaddressed.
- **Payment/routing regressions took longer to fully resolve than expected** — the
  underlying mode-persistence mechanism (TMA vs. shop context) turned out to be more
  fragile than anticipated, and required a genuine architectural look at the
  determination logic rather than a quick patch.
- **Bot ownership transfer** (Telegram token) has not been discussed in concrete
  terms yet with the customer — it's unclear whether NeuroLife wants to take over the
  current bot or register a new one.

---

## Planned response

| Finding | Planned action | Affected artifacts |
|---------|---------------|-------------------|
| Domain/API key pending | Matvey to follow up directly with Misha early in Week 7; do not block other Sprint 5 work waiting on this | `docs/customer-handover.md`, Sprint 5 issues |
| Checkout validation gap | Fixed same Sprint, included in the `[2.1.0]` release | `CHANGELOG.md`, `reports/week6/README.md` |
| Search limitation | Address only if time allows after higher-priority transition work | Sprint 5 backlog (lower priority) |
| Payment/routing fragility | Keep the AGENTS.md guidance about real-device testing for TMA navigation in place; consider a lighter-weight mode-determination mechanism if further issues surface | `AGENTS.md`, `docs/architecture/` |
| Bot ownership transfer unclear | Raise explicitly with Mark at the Week 7 meeting (confirmed for Monday, 11:00) | `docs/customer-handover.md` |