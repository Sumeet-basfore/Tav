# Tav M2 Technical Specification (draft)

**Version:** 0.1.0-m2 · **Status:** PLANNING ONLY — prepared under the
M1-acceptance directive (founder, 2026-12-14). **No M2 production
implementation before founder approval.**
**Inputs honored:** deterministic optimization prioritized before local
inference; uncompressed fallback whenever compression fails verification;
evaluation measures compression ratio, essential-information retention,
incorrect-information introduction, latency and total processing overhead.

---

## 1. Goal

A context-optimization layer for Tav that shrinks the context handed to a
model — deterministically wherever possible — while provably preserving the
information the task needs, with full provenance and a safe fallback.

## 2. Deterministic context filtering (first stage, zero tokens)

Pure Go, no inference, runs on every request:

- **Boilerplate removal:** configurable rule set (regex/literal) stripping
  known noise: repeated headers/footers, template markers, generated
  separators.
- **Duplicate elimination:** exact and near-exact duplicate blocks dropped
  (line-hash + normalized-block hash), first occurrence wins.
- **Out-of-scope removal:** sections irrelevant to the declared task scope
  (declared capability + task keywords), rule-driven, auditable — every
  removal records rule ID and span.
- **Size guard:** if input is already within the target budget, filtering is
  the *only* stage that runs (no retrieval, no compression, no tokens).

## 3. Relevant information retrieval (deterministic first)

- **Phase 1 (M2 default): lexical retrieval** — token-overlap / BM25-style
  scoring of chunks against the task query; deterministic, testable, zero
  tokens. Chunks come from provenance-tracked segments (§6).
- **Phase 2 (optional, profile-gated): local embeddings** — may only use an
  existing local embedding server (TAV-03, e.g. the already-present
  `nomic-embed-text`); enabled per capability profile (§8), never assumed,
  measured before adoption. Not required for M2 acceptance.
- Retrieval outputs a ranked candidate set with scores; the ranking is
  reproducible for identical inputs (seed-free, no model in Phase 1).

## 4. Semantic context compression (inference, last resort)

Invoked **only after** §2 and §3 and only when the context still exceeds the
target budget (directive: deterministic before inference):

- One local inference call (existing gateway, both adapters) producing a
  compressed rendering of the selected chunks.
- Provider chosen via capability profiles (§8) — **never** a
  think-uncontrollable dialect for a hybrid-reasoning model (N1 lesson
  encoded as a profile constraint).
- Every compression call records tokens in/out (TAV-15) into telemetry; the
  compression's own tokens are pipeline overhead (§10 metric 5).

## 5. Exact-input caching with invalidation

- **Key:** SHA-256 over (raw input bytes, pipeline version, filter rule-set
  hash, retrieval config hash, target budget, model + adapter profile ID).
  Exact-input only — no fuzzy keys.
- **Value:** compressed (or deterministically filtered) output + provenance
  list + verification receipt.
- **Invalidation:** TTL expiry; any pipeline/config/model version change
  changes the key (old entries age out); explicit `cache purge`; source-file
  mtime/hash change for file-sourced inputs changes the key. Stale entries
  are never served (mirrors M0 knowledge TTL discipline).
- **Effect:** cache hit costs zero tokens and zero inference — the cheapest
  rung of the deterministic-first ladder.

## 6. Source provenance

- Every chunk carries: source ref (workspace-relative path or `inline`),
  byte span (start/end), source content hash, source mtime.
- Compression output carries the union of its inputs' provenance; the
  verification receipt (§9) references it; telemetry rows for compression
  calls reference the provenance set ID.
- Any result delivered to the caller includes a `sources[]` list so a
  human can trace every retained fact to its origin.

## 7. Essential information preservation

- **Essential set extraction (deterministic):** before compression, mark
  essential spans: all numbers/dates/identifiers/URLs/quoted literals,
  sentences overlapping task-query terms, and explicitly marked segments
  (`!important` style markers in input, if present).
- The essential set is the contract: verification (§9) checks it survives
  compression. Preservation tactics: essential spans are passed to the
  compressor as must-keep constraints and re-injected verbatim if missing
  (deterministic repair before fallback is considered).

## 8. Model and provider capability profiles

Declarative profile per provider/model pair (JSON, validated at config load):

```
{ id, adapter: ollama|openai, model, dialect, think_control: native|none,
  usage_reporting: full|partial|none, max_context_tokens, structured_output: bool,
  verified: bool, notes }
```

- `think_control: none` + hybrid-reasoning model ⇒ profile **must not** be
  selected for compression (N1: `/v1`+qwen3.5-2B integration is not fully
  validated and is excluded from M2 compression duty until N1 closes).
- `verified: false` profiles are refused for compression, allowed only for
  explicitly user-forced runs (not M2 default path).
- Profiles drive adapter selection for §4 and record which profile produced
  each compressed result (accountability for §10).

## 9. Context integrity verification + uncompressed fallback

Post-compression gate — **fail closed**:

1. **Essential retention:** every essential span (§7) present in output
   (exact match for numbers/identifiers/dates; coverage threshold for
   keyword spans).
2. **Incorrect-information check:** no new numbers, dates or identifiers in
   the output that are absent from the input (hallucination tripwire).
3. **Sanity:** valid UTF-8; output smaller than input; structure markers
   intact.

**Fallback rule (directive):** if any check fails — or the compressor errors,
times out, or its profile is refused — the pipeline returns the
**deterministically filtered (uncompressed) context**, records
`fallback: <reason>` in telemetry and in the result, and never delivers
unverified compressed output. Fallback costs tokens *nothing extra* (no
second inference attempt).

## 10. Evaluation strategy (measured before any adoption claim)

New M2 evaluation fixtures (synthetic, gold-annotated — **distinct from and
never overlapping the frozen acceptance dataset**), each carrying: gold
essential facts, distractor content, expected chunk relevance.

| # | Metric | Definition | Evidence |
| --- | --- | --- | --- |
| 1 | **Compression ratio** | 1 − (compressed tokens ÷ pre-compression tokens), server-reported usage on both sides | per-run telemetry + result JSON |
| 2 | **Essential information retention** | gold essential facts present ÷ total gold facts (exact-match for literals) | fixture gold set vs output diff |
| 3 | **Incorrect information introduction** | count of output numbers/dates/identifiers absent from input; **target = 0** | automated input/output entity diff |
| 4 | **Latency** | per stage (filter, retrieval, compression, verification) and end-to-end | stage timestamps |
| 5 | **Total processing overhead** | compression-call tokens + wall time of the whole pipeline vs the uncompressed baseline; **net token delta must be positive** (savings exceed overhead) | ledger + baseline comparison |

**Scenario classes:** already-small input (expect: filter-only, ratio ~0,
zero tokens); boilerplate-heavy (expect: deterministic-only success);
fact-dense long input (compression required, retention = 1.0, introduction =
0); adversarial distractors (retention must hold); provider failure/timeout
(expect: fallback, telemetry `fallback` reason); cache hit/miss/invalidation
(expect: hit = zero tokens, config change = miss).

**Reporting rules:** no compression claim without metrics 1–3; no "savings"
claim without metric 5 net-positive and metric 3 = 0 (extends TAV-15);
N1 exclusion stated in every report until closed.

## 11. Non-goals

No M2 code before founder approval; no acceptance-dataset execution (B3); no
premium calls (B1); no embeddings claim until Phase 2 is separately measured;
no dashboards/MCP/serve; no change to M1 capabilities beyond what the
approved M2 plan later specifies; the V-1 verification-null gap from the
validation exercise is tracked separately (founder to scope: M2 or M1 patch).

## 12. Constraints

CachyOS · RTX 3050 6 GB · existing local servers only · Go · SQLite telemetry
extends (not replaces) M1's ledger · zero paid spend · local conventional
commits only · all M0/M1 evidence preserved byte-for-byte.
