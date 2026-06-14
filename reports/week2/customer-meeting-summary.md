# Customer Meeting Summary — Week 2

## Meeting details

| Field | Value |
|-------|-------|
| Date | 11 June 2026, 13:03 |
| Duration | ~15 minutes |
| Platform | Yandex Telemost (online) |
| Recording | Yes — customer confirmed on recording |
| Transcript publication | Permitted — customer agreed to repository publication |

## Participants

| Role | Identifier |
|------|-----------|
| Customer representative | @pavorkmert |
| Team Lead / Frontend | @n.ionov |
| Backend | @p.iakovleva |

---

## MIT licence consent

Mark verbally confirmed consent to the public MIT-licensed development model during the recorded meeting (11 June 2026). The verbal confirmation is captured on the meeting recording. No separate written message is required — the recorded verbal approval serves as the consent evidence for this submission.

---

## Artifacts demonstrated

1. Product vision: TMA + web shop split, described verbally
2. Core TMA flow: survey → LLM profile → recommendation cards with "Buy" button
3. Initial proposed MVP v1 scope: US-01–US-05
4. Web shop feature list
5. Database schema — demonstrated by Polina via screen share (perfume table: ID, name, image, description, brand, price, matching attributes)

---

## Discussion points and decisions

### Public repository and MIT licence
The team explained that Assignment 2 requires a public repository under MIT licence on the university-hosted GitLab instance. Mark agreed verbally on the recording. The verbal confirmation on the recording serves as the consent evidence for this submission.

### Product vision
The team presented the two-component structure: Telegram Mini App (recommendations) and web shop (purchases). Mark agreed with this split. He explicitly requested that a **cart** be added to the web shop feature list — this was missing from the initial discussion.

### MVP v0
The team explained that MVP v0 is a mock TMA required by the assignment — bot registered, app opens in Telegram, placeholder survey screen, mock backend data. Mark confirmed this is the team's concern for the assignment and does not require his approval on implementation details. His expectation going forward is to receive **design mockups** of both the Mini App and the web shop, along with the chosen technology stack.

### Web shop scope
Confirmed: the web shop is a full e-commerce store with online payment. Mark's instruction on payment integration: **stub the payment flow** for now — build the UI and checkout screens but do not connect a live payment provider. The actual payment service can be integrated later without reworking the UI.

### Database schema
Polina presented the `perfume` table schema via screen share: ID, name, image, description, brand, price, and fragrance matching attributes. Mark reviewed it and confirmed it looks correct and reasonable.

---

## Customer approvals

| Item | Status |
|------|--------|
| User stories as documented | ✅ Approved verbally on recording |
| MoSCoW priorities | ✅ Approved verbally on recording |
| Initial proposed MVP v1 scope (US-01–US-05) | ✅ Approved verbally on recording |
| Database schema | ✅ Approved verbally on recording |
| Product vision (TMA + web shop) | ✅ Approved verbally on recording |
| MIT licence written consent | ✅ Confirmed verbally on recording (11 June 2026) |

---

## Action points

| # | Action | Owner | Due |
|---|--------|-------|-----|
| 1 | ~~Send Mark the MIT consent text~~ — verbal consent captured on recording | — | Done |
| 2 | Add cart to web shop user stories (new US-19) — implementation planned for MVP v1 | Nikita | Before submission |
| 3 | Add stubbed payment flow to web shop user stories (US-20) — implementation planned for MVP v1 | Nikita | Before submission |
| 4 | Prioritise web shop features by MoSCoW and share with Mark separately | Nikita | Next assignment |
| 5 | Share design mockups (TMA + web shop) with Mark when ready | Мадина / Nikita | When Figma is ready |
| 6 | Share tech stack overview with Mark | Nikita | Next check-in |

---

## Changes made after the meeting

| Artifact | Change | Reason |
|----------|--------|--------|
| `user-stories.md` | Added US-19: Add fragrances to cart (Must Have, web shop) | Mark explicitly requested cart |
| `user-stories.md` | Added US-20: Stubbed checkout / payment flow (Should Have, web shop) | Mark confirmed payment stub needed |
