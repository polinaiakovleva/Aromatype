# Changelog

All notable changes to AromaType are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

---

## [Unreleased]

---

## [3.0.0] — 2026-07-19 (Final course release — MVP v3)

### Added — Production Transition

- Connected the production domain and configured HTTPS, replacing the previous
  temporary redirect
- Configured the production OpenRouter API key, replacing the development/test key
- Granted the customer's technical contact (Misha) Owner access to the repository

### Docs

- Finalized `docs/customer-handover.md` with the confirmed final handover level
  (Ready for independent use) and customer-confirmation status (Accepted)
- Updated `docs/roadmap.md` to record Sprint 5 completion and final course-end state
- Updated environment variable status in the handover documentation to reflect
  production configuration (domain, API key)

### Notes

This is the final release of AromaType for the course. The customer (NeuroLife)
gave explicit final confirmation on 15 July 2026 that the delivered product and
documentation are accepted, with the only remaining action being the (completed)
transfer of repository access. See `reports/week7/README.md` and
`docs/customer-handover.md` for full transition detail.

The real Yookassa payment integration remains in mock mode by default; activating
it with a live merchant account is a customer decision post-course (see
`docs/customer-handover.md`).

---

## [2.1.0] — 2026-07-12 (Week 6 trial / handover-candidate release)

### Added

- Real YooKassa payment integration (test mode), replacing the payment stub. Orders are
  paid via a dedicated `POST /api/web/orders/:id/pay` step that returns a YooKassa
  `confirmation_url`; a `POST /api/web/payments/webhook` endpoint confirms payment by
  re-fetching status from YooKassa's API rather than trusting the webhook body (ADR-005)
- Mock payment provider (`PAYMENT_PROVIDER=mock`, default) that simulates the full
  checkout flow without a registered merchant account, for demo and testing
- "Оплатить" button on the order history page for pending orders, redirecting to the
  active payment provider's checkout page
- Cart is automatically cleared after an order is successfully placed

### Fixed

- Web shop no longer misroutes into the Telegram Mini App survey tree after returning
  from a payment redirect inside real Telegram WebView
- Aroma-type result page no longer shows a dead-end "no data" screen after a
  Telegram-triggered mid-navigation reload — falls back to fetching the persisted result
- Fixed a navigation-state race that could leave the survey-completion or checkout flow
  stuck on a permanent loading state inside Telegram WebView
- LLM fallback explanations (shown when the live LLM call fails after retries) are now
  Russian instead of English; responses containing Latin-script drift are now rejected
  and retried instead of shown to the user
- Checkout delivery form now highlights invalid phone/email/address fields inline
  instead of failing silently on submit
- Restored page scroll in the web shop on Android and Telegram Desktop (Windows),
  where it had stopped working

### Changed

- Increased backend HTTP handler test coverage

### Docs

- Added `CONTRIBUTING.md` — contribution and review process
- Rewrote `README.md` and `AGENTS.md` for the current product surface (web shop,
  orders, payments, aroma type)
- Expanded `docs/customer-handover.md` with transition scope, access status, and
  payment-provider activation steps
- Updated `docs/roadmap.md` and `docs/testing.md` coverage figures

---

## [2.0.0] — 2026-07-05

### Added — Aroma Type System v2 (MVP v2)

- Deterministic aroma type classification (Amplifier, Transformer, Refiner, Reactor)
  from 8 survey questions, based on the biological/physiological research brief
  (skin type, temperature, fragrance longevity, skin reaction, hair colour, body type,
  sweating, gender) — replaces the earlier ad-hoc LLM-based classification
- LLM restricted to generating plain-language explanations and family recommendations
  only — no longer on the critical path for classification, improving fault tolerance
- Concrete fragrance recommendations matched by scent family and gender, reusing the
  existing catalogue matching logic
- "Matches your aroma type" visual markers on catalogue product cards, shown in the
  user's aroma-type colour
- Aroma type persistence across sessions with a "Retake test" option in the profile
- Gender-based fragrance filtering (male/female/unisex) applied to recommendations and
  catalogue markers
- Distinct colour palette per aroma type, consistent with the existing design system
- Redesigned home screen centred on the aroma type value proposition, replacing the
  generic "find your perfume" hero
- Telegram bot welcome message with a generated logo and WebApp deep-link buttons
  (direct to survey or directly to the shop)
- Seamless authentication: Telegram identity from the TMA is now propagated to the web
  shop automatically

### Added — Web Shop

- Checkout flow with a payment stub and order confirmation (US-20)
- Catalogue pagination (40 items per page) with infinite scroll
- Catalogue state (loaded items, scroll position) persists across navigation to and
  from product pages

### Added — Quality and Architecture

- `docs/architecture/README.md` with static (component), dynamic (sequence), and
  deployment views, using PlantUML diagrams-as-code
- Four Architecture Decision Records (ADR-001–004) covering backend framework,
  Telegram authentication, LLM provider choice, and JWT web authentication
- `docs/development-process.md` documenting the team's git/review workflow with a
  Mermaid gitGraph diagram
- Hosted documentation site (GitLab Pages + Docsify)
- Quality requirements (`docs/quality-requirements.md`) now cross-link to relevant ADRs
- New automated tests: aroma type scoring (all classification paths and the
  skin-reaction override rule), gender-based filtering, and catalogue pagination

### Fixed

- Cart no longer persists after logout — correctly scoped to the authenticated session
- Web shop now opens inside the TMA instead of an external browser
- Removed duplicate "Retake survey" button and mismatched UI elements from the TMA
- Catalogue black-screen flash and scroll-position reset when returning from a product
  page
- Aroma type descriptions are now consistently in Russian (previously mixed English
  terms leaked into LLM-generated text and family labels)
- Aroma type result page no longer visually collides Transformer and Reactor colours

### Changed

- `docs/roadmap.md`, `docs/definition-of-done.md`, `docs/testing.md`, and
  `docs/user-acceptance-tests.md` updated to reflect Sprint 3 scope, new critical
  modules, and two new UAT scenarios (aroma type methodology, checkout)

---

## [1.1.0] — 2026-06-28

### Added — Quality and Testing

- Automated unit tests for backend critical modules: auth service, recommendation service, cart service
- Automated integration tests: `/recommend` latency (QRT-01), LLM failure handling (QRT-03), cart API
- Automated unit tests for frontend: survey state management, recommendation card rendering
- Go staticcheck as additional CI QA check
- CI pipeline jobs: `go-tests`, `go-staticcheck`, `frontend-tests`, `unit-tests`
- Coverage reports saved as CI artifacts on every pipeline run
- `docs/quality-requirements.md` — three quality requirements (QR-01: latency, QR-02: auth security, QR-03: fault tolerance)
- `docs/quality-requirement-tests.md` — automated QRT definitions and CI evidence
- `docs/testing.md` — testing strategy, critical modules, coverage targets
- `docs/user-acceptance-tests.md` — three UAT scenarios with Sprint 1 Review execution results
- Updated `docs/definition-of-done.md` — added CI, automated tests, and coverage requirements

### Changed — TMA

- Seamless authentication: TMA Telegram identity is now automatically propagated to the web shop — users no longer need to log in separately on the web shop after entering via the Mini App
- Removed duplicate "Retake survey" button in TMA results screen
- Removed grey "Go to Shop" button that did not match design system fonts and spacing
- Removed mismatched blue button that did not fit the colour palette

### Changed — Infrastructure

- Updated `docs/roadmap.md` to reflect Sprint 2 scope and quality work continuity

---

## [1.0.0] — 2026-06-14

### Added — TMA

- Launch AromaType from the Telegram bot (`@aromatype_bot`) via `@twa-dev/sdk` (US-01)
- Multi-step lifestyle survey with multiple-choice cards and progress indicator (US-02)
- Automatic survey submission and transition to results screen (US-21a)
- AI-generated scent profile via OpenRouter (GPT-4o mini) (US-03)
- Fragrance recommendations matched against the seeded 150-entry catalogue (US-04)
- Plain-language explanation on each recommendation card (US-05)
- "Buy" button on recommendation cards linking to the web shop product page (US-13)
- Redesigned TMA survey UI for improved UX

### Added — Web Shop

- Fragrance catalogue page with server-side pagination (US-14)
- Individual product detail page at `/perfumes/:id` (US-14)
- Telegram Login Widget authentication with backend hash verification (US-16)
- Shopping cart — add, remove, and view items, synced with backend (US-19)
- Cart persistence across sessions for authenticated users (US-19)
- Favourites — save fragrances for later (US-17)
- Search and filter fragrances by name, scent family, season, and occasion (US-15)
- Expanded fragrance detail page with full product information (US-22)
- Retake survey option from the TMA results screen (US-06)
- Expanded fragrance details view within the TMA (US-07)
- Mobile-responsive redesign of the web shop interface

### Infrastructure

- PostgreSQL `perfume` schema with seeded catalogue of 150 fragrances
- Go + Gin backend with `/health`, `/recommend`, `/api/v1/perfumes`, `/api/v1/auth/telegram`, and `/api/v1/cart` endpoints
- React + TypeScript + Vite + Tailwind frontend for both TMA and web shop
- Lychee link-checking CI pipeline on the protected default branch

---

## [0.1.0] — 2026-06-11 (MVP v0)

### Added

- Initial deployment of the TMA technical foundation
- Live OpenRouter (GPT-4o mini) integration for scent profile generation
- Placeholder survey welcome screen
- Backend `/health` and `/recommend` endpoints