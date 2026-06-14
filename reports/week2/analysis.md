# Week 2 Analysis — AromaType

## Learning points

### User stories and prioritisation

Writing formal user stories forced us to separate what the user wants from how we plan to build it. Early drafts mixed implementation details into the story body, which we cleaned out during review. The final stories describe user value only; technical decisions appear in notes and constraints.

MoSCoW prioritisation required a consistent rule to apply across both product components. We settled on: a Must Have story is one whose absence means the core user journey cannot be completed at all. This kept the Must Have set small and well-defined — five stories for the TMA core flow, two for the web shop foundation.

Splitting stories by component (TMA vs web shop) turned out to be necessary. Without this distinction, MoSCoW priorities were ambiguous — a Must Have for the web shop is not the same priority level as a Must Have for the current TMA sprint. Adding a Component field to each story resolved this.

The Won't Have category was useful not just for scoping but for recording why features are excluded. US-11 (admin panel) is a legitimate future requirement — documenting the exclusion reason ensures it is not forgotten.

### Prototyping and interface design

Designing a Figma prototype for a Telegram Mini App introduced platform-specific constraints: the Telegram navigation bar, native back button behaviour, safe area insets, and limited vertical space on older devices. Survey step screens in particular required careful layout to avoid overflow. Mapping prototype screens to specific story IDs (US-01–US-05) confirmed that the prototype covers the full MVP v1 scope without drifting into out-of-scope features.

### MVP v0 deployment

MVP v0 was deployed to the team server at `http://10.93.26.174`. The result exceeded the original plan: rather than a mock-only foundation, the deployed build includes a live LLM pipeline (OpenRouter + GPT-4o mini) and a connected PostgreSQL database. Key findings:

- `@twa-dev/sdk` requires the app to be opened inside Telegram to initialise correctly — local browser testing does not trigger the `WebApp.ready()` lifecycle. All smoke-check verification must use a real Telegram client.
- OpenRouter API with GPT-4o mini returns structured JSON that the backend parses and uses correctly. Latency is acceptable for the recommendation use case.
- PostgreSQL schema is live and seeded; Go + Gin backend is stable with `/health` and `/recommend` endpoints verified.
- Application design has been produced in Figma and is awaiting customer approval before being applied to the frontend.

### Customer validation

The Week 2 meeting with Mark (11 June 2026) confirmed the product vision and resolved several open questions. Key learning: Mark does not need to be walked through assignment mechanics — he trusts the team on implementation and wants design and tech stack updates at the product level. Future check-ins should lead with design artefacts rather than process details.

Mark's addition of the shopping cart to the web shop feature list was a concrete correction — we had documented favourites and order history but omitted the cart entirely. This showed that the initial web shop stories were incomplete and that a customer review pass adds real value even at the early documentation stage. The payment stub direction (build the UI, defer the provider integration) also clarified the web shop MVP approach in a way that reduced scope ambiguity.

---

## Validated assumptions

| Assumption | Source | Status |
|------------|--------|--------|
| Telegram is the preferred platform | Assignment 1 interview | ✅ Confirmed |
| No existing MVP; building from scratch | Assignment 1 interview | ✅ Confirmed |
| Full design freedom; no brand book | Assignment 1 interview | ✅ Confirmed |
| No competitor offers a Telegram-native fragrance recommendation tool | Competitive analysis (Assignment 1) | ✅ Confirmed |
| Lifestyle/mood survey is better input than technical note search | Competitive gap analysis | ✅ Confirmed |
| TMA first, web shop second | Week 2 customer meeting | ✅ Confirmed by Mark |
| Web shop is full e-commerce with online payment | Week 2 customer meeting | ✅ Confirmed — payment to be stubbed initially |
| Cart is a required web shop feature | Week 2 customer meeting | ✅ Confirmed — Mark explicitly requested it |
| Database schema (perfume table: ID, name, image, description, brand, price, matching attributes) | Week 2 customer meeting | ✅ Confirmed by Mark via screen share |
| Top-150 popular fragrances as initial catalogue | Internal team decision | ✅ Accepted — not contradicted by Mark |
| Telegram `initData` is sufficient for TMA authentication | Technical research | ✅ Confirmed — no OIDC needed |
| Telegram Login Widget is correct approach for web shop auth | Technical research | ✅ Confirmed — same user ID across both components |
| OpenRouter API with GPT-4o mini is suitable for scent profile generation | MVP v0 technical spike (Matvey) | ✅ Confirmed — LLM returns structured parseable JSON; latency acceptable |

---

## Needs clarification

### Requirements

- **Survey question format:** Finalised as multiple-choice cards during prototype design. No further clarification needed.
- **Cart persistence:** Session-only or persisted across sessions via Telegram user ID? Not discussed with Mark.
- **Payment provider:** Which provider replaces the stub when the web shop launches? To be agreed with Mark before the web shop phase begins.
- **"Buy" button URL structure:** The TMA card links to a web shop product page — URL format needs to be defined once the web shop routing is designed.
- **Web shop MoSCoW breakdown:** Mark asked us to prioritise web shop features by MoSCoW and share with him separately. This is planned for the next assignment.

### Technical

- **Fragrance matching algorithm:** Tag-based matching vs embedding similarity — not yet designed. Required for MVP v1.
- **TMA back-button handling:** Telegram's native back button can close the Mini App unexpectedly if not intercepted during multi-step survey navigation.

---

## Planned response

| Finding | Planned action | Affected artifacts |
|---------|---------------|-------------------|
| Cart missing from initial stories | Added US-19 (Must Have, web shop) | user-stories.md |
| Payment flow needs stub | Added US-20 (Should Have, web shop) | user-stories.md |
| Web shop feature list incomplete | Full web shop MoSCoW breakdown to be agreed with Mark in next assignment | user-stories.md, next meeting |
| Survey question format finalised | Multiple-choice cards confirmed via prototype — update US-02 notes | US-02 notes |
| Fragrance matching not yet designed | Design matching logic as first MVP v1 backend task | US-04 notes |
| Mark wants design updates | Share Figma link with Mark as soon as prototype is ready | Figma prototype |
