# MVP v0 Report — AromaType

## Purpose and description

MVP v0 is a fully deployed, working technical foundation of AromaType. It covers the complete backend pipeline — from survey input through LLM-based scent profile generation to fragrance recommendation output — with a connected PostgreSQL database and a live Telegram Mini App entry point.

The deployed foundation includes:

- Registered Telegram bot (`@aromatype_bot`) with Mini App URL configured via BotFather
- React + TypeScript frontend (Vite, `@twa-dev/sdk`, Tailwind CSS) deployed on the team server, initialising correctly inside Telegram with native theme support
- Go + Gin backend with `/health` and `/recommend` endpoints
- **OpenRouter API (GPT-4o mini)** integrated for live scent profile generation — responses are real LLM output, not hardcoded
- PostgreSQL database with the fragrance table schema and initial seed data

The UI is a placeholder welcome screen with navigation to a survey stub. The multi-step survey UI and styled recommendation cards are planned for MVP v1. The application design has been produced in Figma and is pending customer approval.

---

## Deployment

| Artifact | URL |
|----------|-----|
| Telegram bot | @aromatype\_bot |
| Deployed application | http://10.93.26.174 |
| Backend health endpoint | http://10.93.26.174/health |
| Backend recommend endpoint | http://10.93.26.174/recommend |

---

## Public video demonstration

https://drive.google.com/file/d/1Z1aVMugoMslzzq8cJ1yrDlWhoGnDSI7A/view?usp=sharing

The video is under 2 minutes and demonstrates:
1. Opening @aromatype\_bot in Telegram
2. Mini App loading inside Telegram with correct theme
3. Navigation to the survey placeholder screen
4. Backend `/health` returning `{"status":"ok"}`
5. `/recommend` returning a live LLM-generated recommendation response

---

## Relationship to prototype and proposed MVP v1 stories

| MVP v1 story | What MVP v0 provides |
|---|---|
| US-01: Launch from Telegram bot | Bot registered; TMA URL configured; `@twa-dev/sdk` initialised and verified |
| US-02: Complete lifestyle survey | Welcome screen and navigation scaffold in place |
| US-03: Generate scent profile via LLM | OpenRouter + GPT-4o mini live; `/recommend` returns real structured JSON |
| US-04: Receive recommendations | Backend returns LLM-generated recommendation payload matched against DB |
| US-05: Plain-language explanation | LLM prompt instructs plain-language rationale; included in response output |

The Figma prototype ([link](https://www.figma.com/deck/UBJ8fZfuRRGrLUgQ451sFI/Untitled?node-id=5-157)) communicates the intended MVP v1 user experience and is pending customer approval. MVP v0 uses the same React + Tailwind stack as the prototype.

---

## Current limitations

| Area | Current state |
|------|--------------|
| Survey UI | Placeholder welcome screen; multi-step question flow planned for MVP v1 |
| Fragrance matching | LLM output used directly; full DB-based matching logic planned for MVP v1 |
| Recommendation cards | Not yet styled; raw JSON output only |
| Design approval | Figma design produced; awaiting customer confirmation |

---

## Local setup instructions

```bash
git clone https://gitlab.pg.innopolis.university/n.ionov/aromatype.git
cd aromatype

# Frontend
cd frontend
cp .env.example .env
npm install
npm run dev        # http://localhost:5173

# Backend
cd ../backend
cp .env.example .env   # set OPENROUTER_API_KEY, DB_URL
go mod download
go run ./cmd/server    # http://localhost:8080

# Database
docker compose up -d postgres
```

Full instructions: root `README.md`

---

## Repeatable smoke-check scenario

### Access

1. Open Telegram (mobile or desktop)
2. Search for **@aromatype\_bot** and start a conversation
3. Tap **Open App**

### Steps and expected results

| Step | Action | Expected result |
|------|--------|----------------|
| 1 | Open bot and tap Open App | AromaType Mini App opens inside Telegram without error |
| 2 | Observe the app | Telegram theme applied; title "AromaType" visible |
| 3 | Tap Start | Navigation moves to survey placeholder screen |
| 4 | Open `http://10.93.26.174/health` in browser | `{"status":"ok"}` with HTTP 200 |
| 5 | POST to `http://10.93.26.174/recommend` with body `{"answers":["calm","outdoors","morning"]}` | Live LLM-generated JSON recommendation response returned |

### Pass criteria

All five steps produce the expected result without errors in the Telegram client or browser console.
