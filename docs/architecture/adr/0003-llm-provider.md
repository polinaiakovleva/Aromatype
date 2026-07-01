# ADR-003 — OpenRouter as LLM Provider

- **Status**: Accepted
- **Date**: 2026-07-01
- **Addresses**: QR-01 (latency risk from external call), QR-02 (availability)

## Context

The AromaType survey flow requires an LLM call to generate a personalised scent profile from
survey answers and to rank candidate fragrances. The team needed to choose an LLM provider
before MVP v1 could ship.

Key constraints:
- The LLM call is **synchronous and on the critical user path** — slow responses directly degrade UX.
- The team has no production API credits with OpenAI directly; the project budget is minimal.
- The LLM response must be **structured** (a JSON scent profile) — the model must follow
  instructions reliably.
- University timeline does not allow for self-hosted inference.

Three options were evaluated:

| Option | Description |
|---|---|
| **A — OpenAI API direct** | Call `api.openai.com` with GPT-4o-mini directly. |
| **B — OpenRouter** | Proxy to multiple LLM providers (OpenAI, Anthropic, Mistral, etc.) via a single API key. |
| **C — Google Gemini API** | Use Gemini Flash for free-tier inference. |

## Decision

**Use OpenRouter with the `openai/gpt-4o-mini` model as the sole LLM provider.**

OpenRouter is configured in `backend/internal/infrastructure/llm/client.go`. The backend
sends a single `POST` to `https://openrouter.ai/api/v1/chat/completions` with the survey
answers and candidate fragrance list in the prompt. The response is parsed as a structured
scent profile (JSON).

No fallback provider is wired — if OpenRouter is unavailable, the survey endpoint returns
an error. This is documented as a known availability risk (see Consequences).

## Consequences

**Positive:**
- Single API key covers multiple model providers; switching from GPT-4o-mini to Gemini or
  Claude requires only a model string change, no SDK swap.
- GPT-4o-mini is fast (typical TTFT < 500 ms for short prompts) and instruction-following
  is sufficient for structured JSON output.
- OpenRouter free tier is adequate for university-project traffic volumes.

**Negative / risks:**
- The LLM call is on the critical path for `POST /api/v1/survey`. A provider outage
  blocks survey completion entirely — no fallback is implemented.
- Response time is non-deterministic (1–3 s typical). This means **QR-01's 200 ms
  threshold does NOT apply to the survey endpoint** — documented explicitly in
  `docs/quality-requirements.md` and `docs/architecture/README.md`.
- OpenRouter's uptime depends on both OpenRouter infrastructure and the upstream model
  provider; the compound failure probability is higher than calling OpenAI directly.
- No streaming — the full response is buffered before sending to the client, increasing
  perceived latency.

## Alternatives considered

| Alternative | Why rejected |
|---|---|
| OpenAI API direct | Same latency; no advantage over OpenRouter. OpenRouter adds provider flexibility at zero extra cost. |
| Google Gemini Flash | Instruction-following on structured JSON output was less reliable in testing; would require prompt redesign. |
| Self-hosted (Ollama + Mistral 7B) | University VM has insufficient GPU; CPU inference at 7B scale is too slow for interactive use (> 10 s). |
