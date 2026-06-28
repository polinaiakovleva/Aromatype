# Customer Review Summary — Sprint 1 Review + UAT (Week 4)

## Meeting details

| Field | Value |
|-------|-------|
| Date | 25 June 2026 |
| Duration | ~20 minutes |
| Platform | Yandex Telemost (online) |
| Recording | Yes — customer confirmed on recording |
| Transcript publication | Permitted (reusing previous permission) |

## Participants

| Role | Identifier |
|------|-----------|
| Customer representative | @pavorkmert (Mark) |
| Team Lead | @n.ionov |
| Frontend Developer | @dan.lebedev |

---

## Sprint Goal reviewed

Deliver the complete TMA recommendation flow integrated with the web shop: launch → survey → AI scent profile → recommendations → "Buy" button → web shop catalogue → Telegram auth → cart.

---

## Delivered increment discussed

Mark was given direct access to the product and explored it himself (live UAT). The following was demonstrated:

- TMA survey flow → recommendations with fragrance cards
- "Buy" button redirecting to web shop product page
- Web shop catalogue with search and filters
- Telegram Login Widget authentication
- Cart and favourites functionality

**Mark's overall assessment:** "Not bad, I like it. The things I mentioned are small fixes. Once those are done it will be solid."

---

## UAT results

| Scenario | Result | Notes |
|----------|--------|-------|
| UAT-01: TMA survey → recommendations → Buy → web shop | ✅ Pass | Flow works end-to-end. Mark noted the ngrok redirect is acceptable for now; suggested requesting a proper domain from Misha |
| UAT-02: Search → product page → add to cart | ✅ Pass with issues | Search works. Two search bars found (duplicate — remove top one). Blue button colour doesn't match palette. Web shop opens in external browser instead of inside TMA |
| UAT-03: Authenticate → cart → remove item | ❌ Fail | **Bug found:** cart persists after logout — not linked to authenticated session |

---

## Customer feedback

| # | Feedback point | Priority |
|---|---------------|----------|
| 1 | Survey methodology must be scientifically grounded — determine aroma type from objective characteristics (like colour type methodology). Mark will send a reference bot link | 🔴 High |
| 2 | Web shop must open inside the TMA, not in an external browser | 🔴 High |
| 3 | Seamless auth: user authenticated via TMA initData should be automatically logged into the web shop without a second login | 🔴 High |
| 4 | Bug: cart persists after logout — must be tied to authenticated session | 🔴 High |
| 5 | Swap cart and favourites placement: cart in main nav, favourites in profile | 🟡 Medium |
| 6 | Remove duplicate "Retake survey" button | 🟡 Medium |
| 7 | Remove/redesign grey "Go to Shop" button — doesn't match fonts or spacing | 🟡 Medium |
| 8 | Remove blue button that doesn't match colour palette | 🟡 Medium |
| 9 | Add payment stub (confirmation screen) after checkout | 🟡 Medium |
| 10 | Add fragrance bottle images to recommendation cards | 🟢 Low |

---

## Approval

Mark explicitly approved the overall product direction and stated the increment is acceptable with the listed fixes applied. No rejection of any planned scope was made.

> "Overall, not bad, I like it. Once those are done it will be solid."

Explicit approval of MVP v1 scope: ✅ — captured on recording.

---

## Action points

| # | Action | Owner | Sprint |
|---|--------|-------|--------|
| 1 | Research aroma type methodology; rebuild survey questions based on scientific basis | Matvey / Nikita | Sprint 2 |
| 2 | Open web shop inside TMA (not external browser) | Danil | Sprint 2 |
| 3 | Implement seamless auth: propagate TMA Telegram identity to web shop automatically | Polina | Sprint 2 |
| 4 | Fix bug: clear cart on logout; link cart to authenticated session | Polina | Sprint 2 |
| 5 | Swap cart/favourites in navigation | Danil | Sprint 2 |
| 6 | Remove duplicate "Retake survey" button | Danil | Sprint 2 |
| 7 | Remove/redesign "Go to Shop" button | Danil | Sprint 2 |
| 8 | Remove mismatched blue button | Danil | Sprint 2 |
| 9 | Add checkout payment stub | Polina | Sprint 2 |
| 10 | Add fragrance bottle images to TMA cards | Danil | Sprint 2 |

---

## Resulting Product Backlog updates

New issues to create based on this meeting:

- Bug: Cart not cleared on logout
- Feature: Open web shop inside TMA (no external browser redirect)
- Feature: Seamless TMA → web shop auth
- Feature: Research and implement aroma type methodology
- Feature: Checkout payment stub (US-20 — already in backlog, prioritise)
- UI fix: Remove duplicate retake button
- UI fix: Remove/fix Go to Shop button
- UI fix: Remove blue button
- UI fix: Swap cart/favourites navigation placement
- Enhancement: Add bottle images to TMA recommendation cards