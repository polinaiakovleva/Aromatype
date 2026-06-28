# Week 4 Reflection — AromaType

## Learning points

### Responding to customer feedback

The Sprint 1 Review with Mark surfaced concrete, actionable feedback that directly shaped
Sprint 2 scope. The most valuable insight was about survey methodology — Mark pointed out
that the current questions lack scientific grounding and should be based on objective
characteristics that actually predict fragrance preference (similar to colour type
determination). This shifted our understanding of the product's core value proposition:
the survey is not just a filter, it must determine an "aroma type" in a defensible way.

UAT also revealed a bug (cart persisting after logout) that had not been caught during
internal testing — confirming that customer-executed testing finds different issues than
developer testing.

### Defining quality requirements

Translating vague quality goals ("the app should be fast") into measurable ISO/IEC 25010
scenarios (QR-01: p95 ≤ 200ms per endpoint) forced the team to make explicit decisions
about what "acceptable" means. This was harder than expected — the first drafts were not
measurable enough, and required iteration before they could be linked to automated tests.

### Automating quality requirement tests

Writing QRTs against real endpoints (latency, auth rejection, health check) was more
useful than writing isolated unit tests for the same behaviour. Integration tests caught
edge cases (e.g. auth_date expiry) that unit tests with mocked dependencies would have
missed. The constraint of needing CI to run these tests also exposed the Docker Hub
rate-limit issue on the university runner — a CI infrastructure problem outside our
control that required workarounds.

### CI challenges

The university GitLab runner's `allowed_pull_policies: [always]` setting blocked our
ability to use cached Docker images, causing rate-limit failures on node and golang
images. This was an infrastructure constraint rather than a code problem. The lesson:
CI infrastructure issues can block quality work as effectively as code bugs, and need
to be identified and escalated early rather than debugged at submission time.

### UAT execution

Running UAT with the customer during the Sprint Review (rather than as a separate session)
was efficient — one meeting covered both review and acceptance testing. The key learning
is that the customer should drive the UAT themselves without prompting, which surfaces
usability issues that a guided demo would mask.

---

## Validated assumptions

| Assumption | Source | Status |
|------------|--------|--------|
| Cart should persist across sessions for authenticated users | US-19 implementation | ⚠️ Partially — cart persists but incorrectly survives logout (bug found in UAT) |
| Seamless TMA → web shop auth is feasible via initData propagation | Sprint 2 implementation | ✅ Confirmed — implemented and working |
| UI fixes from Mark's feedback are minor scope | Sprint 2 planning | ✅ Confirmed — all UI fixes completed within Sprint 2 |
| Survey questions need scientific grounding | Mark's Sprint Review feedback | ✅ Confirmed — current methodology is insufficient; research required |
| Customer-executed UAT finds different bugs than developer testing | UAT session 25 June 2026 | ✅ Confirmed — logout/cart bug was not caught in developer testing |
| Docker Hub rate limits would not affect CI | CI setup | ❌ Rejected — rate limits blocked all node/golang CI jobs on university runner |

---

## Friction and gaps

- **CI rate limit:** Docker Hub rate limits on the university runner (`allowed_pull_policies: [always]` only) blocked automated test runs in CI. Tests pass locally but CI evidence is incomplete pending TA guidance on runner credentials.
- **Survey methodology:** The core recommendation logic needs a scientific basis for question design. Mark will send a reference bot; research and redesign is deferred to Sprint 3.
- **Cart/auth bug:** Cart not cleared on logout is a known bug, created as an issue in Sprint 2. Fix depends on the seamless auth implementation being stable first.
- **Coverage numbers:** Line coverage percentages for critical modules cannot be confirmed without a passing CI run. Local coverage meets the 30% threshold based on manual runs.
- **Checkout stub (US-20):** Not yet implemented — deferred to next Sprint due to quality and UI work taking priority this Sprint.

---

## Planned response

| Finding | Planned action | Affected artifacts |
|---------|---------------|-------------------|
| Survey methodology insufficient | Research aroma type methodology (Mark's reference); redesign questions in Sprint 3 | US-02, US-03, `docs/roadmap.md` |
| Cart/logout bug | Fix cart session clearing after seamless auth is stable | Bug issue, US-19 |
| CI rate limit | Escalate to TA; add `allow_failure: true` as temporary workaround to unblock pipeline | `.gitlab-ci.yml` |
| Checkout stub not done | Prioritise US-20 in Sprint 3 | `docs/roadmap.md`, Sprint 3 milestone |
| Coverage unconfirmed in CI | Confirm once CI is fixed; update `docs/testing.md` | `docs/testing.md` |