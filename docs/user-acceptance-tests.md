# User Acceptance Tests — AromaType

UAT scenarios are maintained product assets. This file records scenario definitions
and execution history. The customer executes scenarios during a recorded Sprint Review
session; results are recorded here after execution.

---

## Active UAT scenarios

### UAT-01: Complete TMA survey and follow "Buy" to web shop

**Status:** Active
**User story:** US-02, US-04, US-05, US-13

**Preconditions:**
- Telegram client open (mobile or desktop)
- @aromatype_bot accessible

**Steps (customer executes):**
1. Open @aromatype_bot in Telegram, receive the welcome message with logo and buttons
2. Tap "Пройти опрос на аромотип" — opens the survey directly inside the TMA
3. Complete the aroma type survey (8 questions)
4. View the recommendation results screen
5. Tap "Купить" on any recommended fragrance card

**Expected result:** The product page matching the tapped card opens inside the TMA
(not an external browser).

**Pass criterion:** All 5 steps complete without error.

---

### UAT-02: Search for a fragrance and add it to the cart

**Status:** Active
**User story:** US-15, US-14, US-19

**Steps (customer executes):**
1. Open the web shop catalogue from the bot's "Перейти в магазин" button
2. Use search or filters to find a specific fragrance
3. Open the fragrance detail page
4. Tap "Add to Cart"
5. Open the cart page and verify the item is present

**Expected result:** Selected fragrance appears in the cart with correct details, no
duplicate login required (seamless auth from Telegram identity).

**Pass criterion:** Item appears in cart. No separate login prompt shown.

---

### UAT-03: Manage cart items as an authenticated user

**Status:** Active
**User story:** US-16, US-19

**Steps (customer executes):**
1. With an item in the cart, log out and log back in
2. Open the cart page
3. Remove the item using the remove button

**Expected result:** Cart persists correctly tied to the account; removal clears it.

**Pass criterion:** Item removed successfully; empty state shown; no crash.

---

### UAT-04: Determine aroma type via the new scientific methodology

**Status:** Active (new in Assignment 5)
**User story:** Aroma Type System v2 (Sprint 3)

**Preconditions:** Fresh user with no saved aroma type, or willing to retake the survey.

**Steps (customer executes):**
1. Open the aroma type survey (8 questions covering skin type, temperature, fragrance
   longevity, skin reaction to cosmetics, hair colour, body type, sweating, gender)
2. Answer all questions
3. View the result screen — aroma type name (Amplifier/Transformer/Refiner/Reactor),
   plain-language explanation, and 3–5 concrete recommended fragrances with images
4. Tap "Купить" on a recommended fragrance
5. Return to the profile, verify the aroma type is saved (shows "Подробнее" and
   "Пройти заново" instead of the initial prompt)

**Expected result:** The result is specific and varies meaningfully based on answers
(not always the same type), matches are gender-appropriate, and the type persists
after navigating away.

**Pass criterion:** Result reflects the answers given; type persists in profile;
recommendations are concrete products, not generic categories.

---

### UAT-05: Complete checkout with the payment stub

**Status:** Active (new in Assignment 5)
**User story:** US-20

**Preconditions:** At least one item in the cart, user authenticated.

**Steps (customer executes):**
1. Open the cart with items
2. Tap "Оформить заказ" / proceed to checkout
3. Enter delivery details (phone, email, address)
4. Confirm the order on the payment stub screen

**Expected result:** Order is created and confirmed; payment step is clearly marked
as a stub/simulation; order appears associated with the user's account.

**Pass criterion:** Checkout completes without error; order confirmation is shown.

---

## Execution history

### Sprint 1 Review — 25 June 2026

| Scenario | Result | Notes |
|----------|--------|-------|
| UAT-01 | ✅ Pass | Flow worked end-to-end. Ngrok redirect noted as acceptable for now. |
| UAT-02 | ⚠️ Pass with issues | Search worked; duplicate search bar, colour mismatch, external browser redirect noted — fixed in Sprint 2. |
| UAT-03 | ❌ Fail | Cart persisted after logout — fixed in Sprint 2/3 alongside seamless auth. |

**Customer:** @pavorkmert (Mark)
**Recording:** Provided privately to instructors via Moodle.

### Sprint 3 — Team-verified (customer Sprint Review not held)

The formal Sprint Review with the customer did not take place this Sprint (see
[reports/week5/sprint-review-summary.md](../reports/week5/sprint-review-summary.md)).
The results below were produced by internal team verification, not a
customer-executed session.

| Scenario | Result | Notes |
|----------|--------|-------|
| UAT-01 | ✅ Pass | TMA survey → recommendations → in-app Buy flow confirmed working end-to-end, no external browser redirect. |
| UAT-02 | ✅ Pass | Search and cart confirmed working with seamless auth — no duplicate login prompt. Duplicate search bar and colour issues from Sprint 1 resolved. |
| UAT-03 | ✅ Pass | Cart correctly tied to authenticated session; logout/login and removal behave as expected. |
| UAT-04 | ✅ Pass | New 8-question survey produced varied, gender-appropriate results with concrete fragrance recommendations; aroma type persisted correctly in profile. |
| UAT-05 | ✅ Pass | Checkout with payment stub completed successfully; order confirmation shown. |

**Customer:** @pavorkmert (Mark)
**Recording:** Provided privately to instructors via Moodle.