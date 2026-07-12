# Sprint Review Summary — Sprint 4 (Week 6)

## Meeting details

| Field | Value |
|-------|-------|
| Date | 10 July 2026 |
| Duration | ~17 minutes |
| Platform | Yandex Telemost (online) |
| Recording | Yes — customer confirmed on recording |
| Transcript publication | Permitted (reusing previous permission) |

## Participants

| Role | Identifier |
|------|-----------|
| Customer representative | @pavorkmert (Mark) |
| Team Lead | @n.ionov |
| Other team members present | Yes |

---

## Sprint Goal reviewed

Demonstrate the product improvements made in response to prior feedback (aroma type
methodology, catalogue match markers, checkout flow) and assess transition readiness
ahead of project handover to the NeuroLife team.

---

## Delivered increment discussed

Mark tested the product live via screen share, walking through:

- The Telegram bot and the redesigned aroma-type survey
- Aroma type classification and result screen — asked about the total number of
  types and named two of the four correctly (Transformer, Reactor) unprompted;
  positively noted the survey question design
- Catalogue: viewing a specific product page from a recommendation, the aroma-type
  match marker (colored droplet icon, one distinct color per type)
- Checkout flow, including a test order attempt

**Mark's overall assessment:** "Overall I like it so far — you've done solid work."

---

## Customer feedback

| # | Feedback point | Priority |
|---|---------------|----------|
| 1 | Search only matches name/brand, not scent notes or keywords (e.g. searching "bergamot" does not return matching fragrances) | 🟡 Medium |
| 2 | Checkout form accepts invalid email/phone without any validation feedback — should highlight invalid fields (e.g. in red) before the user can proceed | 🔴 High |
| 3 | Cart cannot be added to directly from the recommendation screen — user must go through the product page first | 🟢 Low (confirmed as expected current behaviour, not blocking) |

---

## Transition / handover discussion

- Team presented the customer-handover documentation file (repository structure,
  main documentation) via screen share
- Mark asked whether the team should send the documentation to Misha for a technical
  completeness review — team confirmed the documentation covers what is required for
  the course assignment; Mark agreed this is sufficient
- **Access arrangement confirmed:** Mark will add Misha to the repository with Owner
  permissions (rather than the team sending a zipped export)
- Team requested two items to proceed with the technical handover:
  - **OpenRouter API key** — currently using a personal/test key. Mark questioned why
    the team specified GPT-4o mini specifically ("why the small one?") and instructed
    the team to just ask Misha for a proper key; team will request one without
    constraining it to the mini variant
  - **Domain** — team also flagged this is still needed from Misha; Mark confirmed to
    request it directly

---

## UAT results (informal, customer-driven exploration during the call)

Mark explored the product independently during the call rather than following
pre-scripted UAT-01–05 steps exactly, but effectively covered the core flows:

| Area | Result | Notes |
|------|--------|-------|
| Survey → aroma type result | ✅ Pass | Completed successfully; positive feedback on question design |
| Catalogue → product page → match marker | ✅ Pass | Confirmed marker visibility and per-type colour |
| Search | ⚠️ Pass with issues | Works for name/brand; does not support note/keyword search (feedback #1) |
| Checkout | ⚠️ Pass with issues | Order flow completes; missing input validation feedback (feedback #2) |

---

## Approval / transition status

Mark did not give final formal acceptance of the handover during this call — he
explicitly framed it as **not yet final**:

> "Make the fixes we discussed and we'll take another look. Overall I like it so far
> — you've done solid work."

This is recorded as: **Accepted with follow-up items** — positive overall assessment,
contingent on addressing the checkout validation issue (and optionally the search
improvement) before final sign-off.

**Handover level reached at this point:** Ready for independent use, pending the
above fixes and pending Misha's technical review of the handover documentation and
repository access setup.

---

## Action points

| # | Action | Owner | Sprint |
|---|--------|-------|--------|
| 1 | Add input validation feedback (highlighting) for invalid email/phone in checkout | Danil / Polina | Sprint 5 |
| 2 | Improve search to support note/keyword matching, not just name/brand | Polina | Sprint 5 (if time allows — right now do not do it) |
| 3 | Request OpenRouter API key from Misha (not constrained to mini model) | Matvey | Sprint 5, immediate |
| 4 | Request production domain from Misha | Matvey | Sprint 5, immediate |
| 5 | Add Misha as Owner on the repository (Mark to action on his side) | Mark / Misha | Before next meeting |
| 6 | Have Misha review the customer-handover documentation for technical completeness | Misha | Before next meeting |
| 7 | Reschedule follow-up meeting | Nikita | Monday, 11:00–14:00 (confirmed) |

---

## Next meeting

**Confirmed:** Monday (start of Week 7), 11:00.

---

## Resulting Product Backlog updates

New issues to create for Sprint 5 based on this meeting:

- Bug/UX: Checkout — highlight invalid email/phone fields before submission
- Feature (lower priority): Search by scent note/keyword, not just name/brand
- Transition: Request and configure production OpenRouter API key (non-mini model, per Mark's guidance — confirm actual model choice with team before switching)
- Transition: Request and configure production domain
- Transition: Confirm Misha's repository access and handover documentation review