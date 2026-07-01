# Changelog

All notable changes to AromaType are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

---

## [1.1.0] — 2026-07-01 (MVP v2)

Customer feedback from Sprint 1 Review (UAT session with @pavorkmert) drove this release.

### Fixed

- Square fragrance images on recommendation and catalogue cards — images were stretching to
  fill non-square containers; now use `object-cover` with a fixed aspect ratio (feedback #10)
- Results screen padding — cards were flush against the viewport edges on mobile (regression)
- Cart icon in the main navigation now opens the cart sheet directly without a full page
  reload (feedback #5 — swap cart/favourites placement; cart is now primary nav item)

### Added

- Checkout page with phone number format input — implements the payment stub requested in
  feedback #9; shows an order confirmation screen after submitting cart items (US-20)

### Changed

- Navigation order: cart moved to primary nav position; favourites accessible via profile
  (feedback #5)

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
- Go + Gin backend with `/health`, `/recommend`, `/api/v1/perfumes`,
  `/api/v1/auth/telegram`, and `/api/v1/cart` endpoints
- React + TypeScript + Vite + Tailwind frontend for both TMA and web shop
- Lychee link-checking CI pipeline on the protected default branch

---

## [0.1.0] — 2026-06-11 (MVP v0)

### Added

- Initial deployment of the TMA technical foundation
- Live OpenRouter (GPT-4o mini) integration for scent profile generation
- Placeholder survey welcome screen
- Backend `/health` and `/recommend` endpoints