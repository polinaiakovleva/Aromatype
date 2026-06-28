# User Acceptance Tests — AromaType

UAT scenarios are maintained product assets. This file records scenario definitions
and execution history. The customer executes scenarios during a recorded Sprint Review
session; results are recorded here after execution.

---

## Active UAT scenarios

### UAT-01: Complete TMA survey and follow "Buy" to web shop

**User story:** US-02, US-04, US-05, US-13

**Preconditions:**
- Telegram client open (mobile or desktop)
- @aromatype_bot accessible
- Web shop deployed at http://10.93.26.174

**Steps (customer executes):**
1. Open @aromatype_bot in Telegram and tap Open App
2. Complete the lifestyle survey (5–7 questions, multiple-choice cards)
3. View the recommendation results screen (3–5 fragrance cards)
4. Tap the "Buy" button on any recommendation card
5. Verify the web shop product page opens with the correct fragrance

**Expected result:** The product page matching the tapped card opens in the browser.
Cart button is visible on the product page.

**Pass criterion:** All 5 steps complete without error. Product page shows the correct
fragrance name and brand.

---

### UAT-02: Search for a fragrance and add it to the cart

**User story:** US-15, US-14, US-19

**Preconditions:**
- Web shop open at http://10.93.26.174
- User is logged in via Telegram Login Widget (or logs in during the scenario)

**Steps (customer executes):**
1. Open the web shop catalogue page
2. Use the search bar or filter controls to find a specific fragrance by name or category
3. Open the fragrance detail page
4. Tap "Add to Cart"
5. Open the cart page and verify the item is present with correct name and price

**Expected result:** The selected fragrance appears in the cart with the correct details.
Cart icon in the header updates its count.

**Pass criterion:** Item appears in cart. Total price is correct. No errors shown.

---

### UAT-03: Manage cart items as an authenticated user

**User story:** US-16, US-19

**Preconditions:**
- Web shop open at http://10.93.26.174
- At least one item already in cart (can follow UAT-02)

**Steps (customer executes):**
1. Sign in via the Telegram Login Widget if not already signed in
2. Open the cart page (/cart)
3. Verify the previously added item is present (cart persists after login)
4. Remove the item using the remove button
5. Verify the cart shows an empty state

**Expected result:** Cart is empty after removal. Empty state message and
"Browse catalogue" link are visible.

**Pass criterion:** Item removed successfully. Total resets to zero. No crash or
blank screen shown.

---

## Execution history

### Sprint 1 Review — 25 June 2026

| Scenario | Result | Notes |
|----------|--------|-------|
| UAT-01: TMA survey → recommendations → Buy → web shop | ✅ Pass | Flow works end-to-end. Ngrok redirect acceptable for now. Domain requested from Misha. |
| UAT-02: Search → product page → add to cart | ⚠️ Pass with issues | Search works. Two search bars found (remove top one). Blue button colour mismatch. Web shop opens in external browser — should open inside TMA. |
| UAT-03: Authenticate → cart → remove item | ❌ Fail | Bug: cart persists after logout. Cart must be tied to authenticated session. |

**Customer:** @pavorkmert (Mark)
**Recording:** Provided privately to instructors via Moodle.

### Follow-up PBIs

Issues will be created in GitLab based on UAT failures and customer feedback received during this session. See `reports/week4/customer-review-summary.md` for the full list of action points.
