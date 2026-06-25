# Testing Strategy — AromaType

## Overview

AromaType uses **Vitest** with **React Testing Library** for unit and component testing.

The frontend has two rendering targets sharing one codebase:
- **TMA** (`frontend/src/tma/`) — Telegram Mini App (survey → recommendations)
- **Web** (`frontend/src/web/`) — Web marketplace (catalogue, cart, orders)

## Running tests

```bash
cd frontend
npm install           # first time only
npm test              # run all tests once
npm run test:watch    # watch mode
npm run test:coverage # with coverage report
```

## Test locations

| Component | Test file |
|---|---|
| `SurveyCard` (TMA) | [`frontend/src/components/__tests__/SurveyCard.test.tsx`](../frontend/src/components/__tests__/SurveyCard.test.tsx) |
| `PerfumeCard` (TMA) | [`frontend/src/components/__tests__/PerfumeCard.test.tsx`](../frontend/src/components/__tests__/PerfumeCard.test.tsx) |
| `Survey` page (TMA) | [`frontend/src/pages/__tests__/Survey.test.tsx`](../frontend/src/pages/__tests__/Survey.test.tsx) |
| `PerfumeCard` (Web) | [`frontend/src/web/components/__tests__/PerfumeCard.web.test.tsx`](../frontend/src/web/components/__tests__/PerfumeCard.web.test.tsx) |

## Critical modules and coverage

| Module | Why critical | Target coverage |
|---|---|---|
| `src/components/SurveyCard` | Core TMA UI — all survey interactions | ≥ 30% |
| `src/components/PerfumeCard` | TMA recommendations display + buy action | ≥ 30% |
| `src/pages/Survey` | Multi-step flow, navigation, answer collection | ≥ 30% |
| `src/web/components/PerfumeCard` | Web catalogue card — navigation + favourites | ≥ 30% |

Coverage threshold enforced in `vite.config.ts` (`thresholds.lines: 30`).

## What is tested

### SurveyCard — 8 tests
- Renders question text and all options
- `onSelect` called with correct value on click
- Selected option gets `option-selected` CSS class (single mode)
- No confirm button in single mode
- Confirm button disabled when nothing selected (multi mode)
- Confirm button enabled when option selected (multi mode)
- `onConfirm` called on confirm button click
- Multiple options marked selected simultaneously (multi mode)

### PerfumeCard TMA — 7 tests
- Renders perfume name, brand, reason text
- All notes rendered (top + middle + base combined)
- Buy button present
- `openExternalLink` called with `/perfume/:id` URL on click
- Note elements count matches total notes count

### Survey page — 7 tests
- Renders first step question and options
- Shows step progress indicator ("Шаг 1 из N")
- Advances to next step on single option click + progress updates
- Stays on multi-select step after selecting option
- Navigates to `/loading` with answers after all steps done
- `useBackButton` receives a function callback
- Back callback navigates to `/` on first step

### PerfumeCard Web — 12 tests
- Renders brand, name, formatted price
- Navigates to `/perfume/:id` on card click
- Applies `perfume-card--alt` class on odd index
- No alt class on even index
- Shows placeholder when no image URL
- Shows `<img>` when image URL provided
- No fav button when `onFavToggle` not provided
- Fav button shown when `onFavToggle` provided
- `onFavToggle` called with correct perfume id
- Active label when `isFav=true`
- Fav click does not trigger card navigation (stopPropagation)

## Mocking strategy

| Mock | Reason |
|---|---|
| `../../hooks/useTelegram` | No Telegram WebApp in jsdom |
| `react-router-dom` `useNavigate` | Capture navigation calls without real router history |
| `MemoryRouter` wrapper | Provide router context for components using `useNavigate` |

## API client

`frontend/src/api/client.ts` uses **axios** with two instances:
- `publicApi` — `/api/v1`, no auth (catalogue)
- `webApi` — `/api/web`, JWT Bearer from `localStorage`

Components tested here do not call the API directly, so no axios mocking is needed.
For future page-level tests requiring API calls, mock with `vi.mock('../../api/...')`.

## Backend testing

Backend (Go) tests are maintained by teammates:
- Unit tests: `backend/internal/.../*_test.go`
- Run with: `cd backend && go test ./...`
