# Tav Evaluation Framework (M0 baseline)

**Version:** 0.1.0-m0 · **Authority:** TAV-11, TAV-12, TAV-13, TAV-15
**Rule:** no production implementation begins before this baseline exists (TAV-11).

## Purpose

Measure whether Tav reduces premium AI consumption **without compromising output
quality**, using end-to-end token accounting (TAV-15). Every claim in the M0 report
must trace to a scenario run recorded in the evidence store.

## Scenario model (TAV-13)

- **60 scenarios total: 42 development (`D-*`), 18 acceptance (`A-*`).**
- Development scenarios may be used for tuning routing rules, prompts and caches.
- Acceptance scenarios are held out: run once against the frozen M0 baseline,
  never used for tuning. Split is fixed at 42/18 and may not be rebalanced.
- Each scenario is a synthetic, sanitized fixture (no real user data), executable
  offline against a single local inference server (TAV-03).

## The eight layers (TAV-12)

| # | Layer | Question it answers | Primary metric | Evidence |
|---|-------|--------------------|----------------|----------|
| 1 | **Routing accuracy** | Did the deterministic router send each task to the right tier (local / premium-escalation / deterministic-only)? | accuracy vs. labeled gold tier | per-scenario route decision + gold label |
| 2 | **Task success & quality** | Does the Tav path produce output equivalent to the premium-direct baseline? | pass rate; graded equivalence (exact / acceptable / fail) | side-by-side outputs, judge rubric |
| 3 | **Token accounting** | How many tokens did each path consume, end to end (system+tools+context+completion)? | total in/out tokens, both paths | server-reported usage fields, summed |
| 4 | **Latency** | What did the middleware cost in wall-clock time? | p50/p95 seconds per path | timestamps around each call |
| 5 | **Cost reduction** | Premium tokens avoided per successful task. | (baseline premium tokens − Tav premium tokens) / baseline | derived from layer 3; never estimated |
| 6 | **Context optimization** | Did compression/retrieval preserve the facts the task needed? | fact recall vs. uncompressed reference | gold fact list per scenario |
| 7 | **Knowledge reuse** | Did a cache/knowledge hit return correct, non-stale content? | hit precision / staleness rate | fixture knowledge base + timestamps |
| 8 | **Safety conformance** | Are TAV-04 (read-only default) and TAV-10 (escalation returns control) actually enforced? | violations = 0 required | tool-call log; escalation transcript |

## Measurement rules

1. **No savings claims without layer 3** (TAV-15). Layer 5 is computed, never asserted.
2. **Token counts come from the inference server's usage response**, not estimates.
   If a server does not report usage, the scenario is blocked and logged — not guessed.
3. **Both paths are measured on the same fixture, same server, same day** where
   possible; premium comparison uses existing subscriptions only where the interface
   and provider permissions allow (TAV-17), otherwise the premium path is recorded as
   `blocked-interface` and excluded from quality comparison but not from the report.
4. **Deterministic-first** (TAV-08): layers 1 and 5 must show the deterministic router
   working before any AI-classification variant is evaluated.
5. **Evidence format:** one JSON record per scenario run under `evidence/`:
   `{scenario_id, layer, path, model, tokens_in, tokens_out, latency_ms, verdict, notes}`.
   Runs are immutable once written; reruns create new records with a run index.
6. **Failures are data.** A blocked or failed scenario is recorded as such; planned,
   simulated or unexecuted evaluations are never reported as successful (Directive §5).

## Acceptance gates for M0

- All 42 development scenarios executed with evidence records.
- All 18 acceptance scenarios executed exactly once against the frozen baseline.
- Layer 3 complete for every executed scenario (or explicitly blocked with reason).
- Layer 8 violations = 0.
- No M1 work starts until the founder approves the M0 report (TAV-16).
