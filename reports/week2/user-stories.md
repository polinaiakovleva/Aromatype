# User Stories — AromaType

## Personas

### Persona 1: Fragrance Seeker
A Telegram user who wants to discover a fragrance that fits their lifestyle and personality but has no background in perfume terminology (notes, accords, families). They want short, plain-language recommendations they can act on immediately without additional research.

### Persona 2: Gift Buyer
A user shopping for a fragrance as a gift. They want to answer lifestyle questions on behalf of a recipient and receive suggestions they can confidently purchase, without needing to consult a specialist.

### Persona 3: Web Shop Customer
A user who browses and purchases fragrances on the AromaType web shop. They may arrive directly or be redirected from a TMA recommendation card. They want a familiar e-commerce experience with Telegram-based login.

---

> **Product scope note:** AromaType consists of two components — a **Telegram Mini App (TMA)** for personalised fragrance recommendations, and a **web shop** for browsing and purchasing. Both are in scope for the course. The initial MVP v1 focuses on the TMA component; the web shop is planned for the subsequent development phase. Each story is labelled with its component.

---

## US-01: Launch app from Telegram bot

**Requirement status:** Active
**MoSCoW priority:** Must Have
**Component:** TMA

As a Fragrance Seeker,
I want to open AromaType directly from the Telegram bot,
so that I can start the experience without leaving Telegram or installing a separate application.

### Notes and constraints

- Entry point is a Telegram Mini App launched via a bot button or inline command.
- `@twa-dev/sdk` handles TMA lifecycle initialization and theme token injection.
- The bot must be registered via BotFather with the Mini App URL configured.
- The app must handle the Telegram safe area (top/bottom insets) and the native back button.

---

## US-02: Complete lifestyle survey

**Requirement status:** Active
**MoSCoW priority:** Must Have
**Component:** TMA

As a Fragrance Seeker,
I want to answer a short lifestyle and mood survey of 5–7 questions,
so that the app has enough context to generate a personalised scent profile for me.

### Notes and constraints

- Questions must be phrased in plain language with no perfume jargon.
- Target completion time: under 2 minutes.
- Answer format: multiple-choice cards, finalised during prototype design.
- Each question is displayed on its own screen or step to reduce cognitive load.
- Survey progress indicator (e.g., "Step 2 of 6") must be visible.

---

## US-03: Generate scent profile via LLM

**Requirement status:** Active
**MoSCoW priority:** Must Have
**Component:** TMA

As a Fragrance Seeker,
I want the app to analyse my survey answers and construct a scent profile using an AI model,
so that my recommendations reflect my actual preferences rather than generic popularity rankings.

### Notes and constraints

- Backend forwards survey answers to LLM (OpenRouter API, GPT-4o mini); LLM returns a structured scent profile (JSON).
- The scent profile is intermediate data; it is not displayed to the user in MVP v1.
- LLM prompt must be deterministic enough to produce consistent, parseable output.
- Latency target: scent profile generation under 5 seconds.

---

## US-04: Receive fragrance recommendations

**Requirement status:** Active
**MoSCoW priority:** Must Have
**Component:** TMA

As a Fragrance Seeker,
I want to receive 3–5 fragrance recommendations matched to my scent profile,
so that I have a short curated list to explore or purchase from.

### Notes and constraints

- Matching is performed server-side against the fragrance catalogue (PostgreSQL).
- Catalogue seeded with the top 150 most popular fragrances.
- Response must contain at least 3 results.
- Results must be relevant to the generated profile; random or popularity-only results are not acceptable.
- Each recommendation card displays: fragrance name, brand, image (if available), and a brief summary.

---

## US-05: Read plain-language recommendation explanation

**Requirement status:** Active
**MoSCoW priority:** Must Have
**Component:** TMA

As a Fragrance Seeker,
I want each recommendation card to include a short plain-language explanation of why this fragrance suits me,
so that I understand the reasoning without needing any expertise in perfumery.

### Notes and constraints

- Explanation is generated or templated by the LLM based on the user's scent profile, not a generic product description.
- Maximum length: 2–3 sentences per card.
- Must not use unexplained technical terms.
- This is a core differentiator versus all five competitors identified in Assignment 1.

---

## US-06: Retake the survey

**Requirement status:** Active
**MoSCoW priority:** Should Have
**Component:** TMA

As a Fragrance Seeker,
I want to restart the survey at any time from the results screen,
so that I can get updated recommendations if my mood, occasion, or preferences have changed.

### Notes and constraints

- A "Start over" or "Try again" action must be accessible from the results screen.
- Retaking simply re-launches the survey flow from step 1.

---

## US-07: View expanded fragrance details

**Requirement status:** Active
**MoSCoW priority:** Should Have
**Component:** TMA

As a Fragrance Seeker,
I want to tap on a recommendation card to see additional information about the fragrance (e.g., brand, scent family, season suitability, and typical occasion),
so that I can decide whether it matches what I am looking for before going to the web shop.

### Notes and constraints

- Detail view is an expanded card or bottom sheet within the TMA — no external navigation required.
- All data is sourced from the fragrance database.
- Link to the web shop product page is included (see US-13).

---

## US-08: Share a recommendation card

**Requirement status:** Active
**MoSCoW priority:** Could Have
**Component:** TMA

As a Fragrance Seeker,
I want to share a recommendation card with a friend via Telegram,
so that I can ask for a second opinion or pass along a suggestion I enjoyed.

### Notes and constraints

- Implementation options: Telegram's native share sheet, or a screenshot-friendly card layout.
- Lower priority than the core recommendation flow; can be deferred if time-constrained.

---

## US-09: Answer survey for a gift recipient

**Requirement status:** Active
**MoSCoW priority:** Could Have
**Component:** TMA

As a Gift Buyer,
I want to specify at the start of the survey that I am choosing a fragrance for someone else and answer questions about them,
so that the recommendations fit the recipient rather than my own preferences.

### Notes and constraints

- Implemented as a "Who is this for?" selection at the start: **Me** / **Someone else**.
- If "Someone else" is selected, question wording adjusts accordingly.
- Requires survey copy changes only; no additional backend logic.

---

## US-10: View recommendation history

**Requirement status:** Active
**MoSCoW priority:** Could Have
**Component:** TMA

As a Fragrance Seeker,
I want to see a history of my previous recommendation sessions,
so that I can revisit fragrance ideas I received in the past.

### Notes and constraints

- Feasible via Telegram user ID from `initData` — no separate account system required.
- Sessions stored in PostgreSQL keyed by Telegram user ID.
- Requires backend to persist session results, not just return them.

---

## US-11: Admin panel for fragrance database

**Requirement status:** Active
**MoSCoW priority:** Won't Have
**Component:** Web shop / Internal

As a product administrator,
I want a web-based interface to add, edit, and remove fragrance entries from the catalogue,
so that the recommendation database can be maintained without requiring direct database access.

### Notes and constraints

**Won't Have for this course:** the fragrance catalogue is seeded manually with 150 entries. An admin UI is out of scope for the course timeline but is a valid post-course addition.

---

## US-13: Go to web shop from recommendation card

**Requirement status:** Active
**MoSCoW priority:** Should Have
**Component:** TMA → Web shop

As a Fragrance Seeker,
I want to tap a "Buy" button on a recommendation card and be taken to the corresponding product page on the web shop,
so that I can purchase a fragrance I liked without having to search for it manually.

### Notes and constraints

- Opens the web shop product URL in the Telegram in-app browser or system browser.
- Requires web shop product pages to exist and have stable URLs (US-14 dependency).
- Button can be a simple external link in MVP; deep linking can be refined later.

---

## US-14: Browse fragrance catalogue on web shop

**Requirement status:** Active
**MoSCoW priority:** Must Have
**Component:** Web shop

As a Web Shop Customer,
I want to browse the full fragrance catalogue on the web shop,
so that I can explore available fragrances and find one to purchase.

### Notes and constraints

- Catalogue page displays all available fragrances with name, brand, image, and price.
- Pagination or infinite scroll for 150+ entries.
- Web shop phase; not part of TMA MVP v1.

---

## US-15: Search and filter fragrances on web shop

**Requirement status:** Active
**MoSCoW priority:** Should Have
**Component:** Web shop

As a Web Shop Customer,
I want to search by name and filter by scent family, season, or occasion,
so that I can quickly narrow down the catalogue to fragrances that interest me.

### Notes and constraints

- Search: text input against fragrance name and brand.
- Filters: scent family, season, occasion — matching fields in the fragrance DB.
- Web shop phase.

---

## US-16: Authenticate via Telegram on web shop

**Requirement status:** Active
**MoSCoW priority:** Must Have
**Component:** Web shop

As a Web Shop Customer,
I want to log in to the web shop using my Telegram account,
so that I don't need to create a separate account or remember a password.

### Notes and constraints

- Implemented via the official Telegram Login Widget (not OIDC).
- Backend verifies the hash using the bot token — same verification logic as TMA `initData`.
- Telegram user ID is the identity key across both TMA and web shop.
- Web shop phase.

---

## US-17: Add fragrance to favourites

**Requirement status:** Active
**MoSCoW priority:** Could Have
**Component:** Web shop

As a Web Shop Customer,
I want to save fragrances to a favourites list,
so that I can return to them later without having to search again.

### Notes and constraints

- Requires authentication (US-16) to persist favourites across sessions.
- Favourites stored in PostgreSQL keyed by Telegram user ID.
- Web shop phase.

---

## US-18: View order history

**Requirement status:** Active
**MoSCoW priority:** Could Have
**Component:** Web shop

As a Web Shop Customer,
I want to see a history of my past orders on the web shop,
so that I can track purchases and reorder fragrances I liked.

### Notes and constraints

- Requires authentication (US-16).
- Requires checkout/payment flow to be implemented first.
- Web shop phase; lower priority than catalogue and authentication.

---

## US-12: Sample ordering

**Requirement status:** Removed
**Previous MoSCoW priority:** Could Have

As a Fragrance Seeker,
I want to order a sample of a recommended fragrance directly from the app,
so that I can try it before committing to a full-size purchase.

**Reason:** Removed during Assignment 1 scoping. Requires payment processing, supplier agreements, and fulfilment logistics that are out of scope for a university course project.

---

## Initial proposed MVP v1 scope

The following **Must Have** stories form the initial proposed MVP v1 scope. MVP v1 covers the **TMA component** only.

| ID | Title | Component |
|----|-------|-----------|
| US-01 | Launch app from Telegram bot | TMA |
| US-02 | Complete lifestyle survey | TMA |
| US-03 | Generate scent profile via LLM | TMA |
| US-04 | Receive fragrance recommendations | TMA |
| US-05 | Read plain-language recommendation explanation | TMA |

These five stories cover the complete TMA core flow end-to-end: **launch → survey → AI profile generation → fragrance matching → recommendation display with explanation**. Web shop stories (US-14, US-16) are Must Have for the web component and will form the basis of a subsequent MVP scope once the TMA is delivered.

---

## US-19: Add fragrances to cart

**Requirement status:** Active
**MoSCoW priority:** Must Have
**Component:** Web shop

As a Web Shop Customer,
I want to add fragrances to a shopping cart,
so that I can collect multiple items before proceeding to checkout.

### Notes and constraints

- Cart persists within the session; persistence across sessions requires authentication (US-16).
- Cart must display item count, names, and total price.
- Added at Mark's explicit request during the Week 2 customer meeting.

---

## US-20: Checkout with stubbed payment

**Requirement status:** Active
**MoSCoW priority:** Should Have
**Component:** Web shop

As a Web Shop Customer,
I want to go through a checkout flow and confirm my order,
so that I can complete a purchase from the web shop.

### Notes and constraints

- Payment UI and checkout screens must be fully implemented.
- Live payment provider integration is explicitly deferred — the payment step is stubbed (simulated confirmation without real transaction processing).
- Stub must be replaceable with a real payment provider without reworking the surrounding UI.
- Confirmed direction by Mark during the Week 2 customer meeting.
