# LLM Usage Report — Sprint 2 (Week 5)

## Tools used

| Tool | Purpose |
|------|---------|
| Claude Code (claude-sonnet-4-6) | Code generation, architecture docs, ADR drafting, test writing |
| OpenRouter / GPT-4o-mini | Production: survey scent profile generation (no change this sprint) |

## How Claude Code was used

### Code generation

- Generated initial scaffolding for `backend/integration/main_test.go` and all integration
  test files; reviewed and adjusted to match actual handler signatures and error formats
- Generated `docs/architecture/adr/0003-llm-provider.md` and `0004-jwt-web-auth.md`
  from the ADR template in CLAUDE.md
- Generated `docs/development-process.md` structure; content verified against actual team
  workflow and corrected where the AI made assumptions

### What was useful

- ADR drafting: the AI understood the trade-off structure and produced well-reasoned
  "Alternatives considered" sections that were accurate given the context provided
- Test scaffolding: generating the fixture helpers (`seedPerfume`, `validJWT`, `expiredJWT`,
  `validWidgetFields`) saved approximately 2 hours of boilerplate writing
- Documentation: the week5 report index and cross-linking between docs/ADRs/QRTs

### What required human correction

- The AI initially generated `applyMigrations` reading from a hardcoded path; corrected to
  use a path relative to the test binary location
- ADR-003 initially understated the latency risk of the LLM call; expanded the
  Consequences section to be more explicit
- Integration tests for `TestWebCart_AddAndGet` needed adjustment: the AI assumed a
  different request body format than the actual handler accepts

## Prompts used (summary)

Prompts were based on the CLAUDE.md specification (Steps 21–25). Each step was provided
as a structured prompt with the existing file paths and expected output format. The AI
was instructed to match existing code conventions (pgx/v5, gin.HandlerFunc, error format).

## Assessment

LLM assistance reduced time-to-first-draft for all documentation and test scaffolding.
Human review was necessary for every generated file — particularly for code that needed to
match exact API contracts and for ADR content that required accurate project history.
Net time saving estimated at 4–6 hours across the sprint.
