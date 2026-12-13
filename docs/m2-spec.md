# Tav M2 Technical Specification

**Version:** 0.2.0-m2 · **Status:** APPROVED WITH AMENDMENTS — M2
Authorization (founder, 2026-12-14). Supersedes v0.1.0-m1; updated **before**
M2 implementation begins (authorization boundary).
**Prohibitions:** no HTTP server, no MCP, no paid API, no cloud, no push,
no merge, no M3. All prior evidence and frozen datasets preserved.

---

## 1. Goal

A context-optimization layer that shrinks the context handed to a model —
deterministically wherever possible — while provably preserving essential
information, with full provenance, safe caching, and a fail-closed fallback.

## 2. Deterministic context filtering (first stage, zero tokens)

Pure Go, no inference, runs on every request:

- **Boilerplate removal:** configurable rule set (regex/literal) stripping
  known noise: repeated headers/footers, template markers, generated
  separators. Every removal records rule ID and span.
- **Duplicate elimination:** exact and normalized near-duplicate blocks
  dropped, first occurrence wins.
- **Out-of-scope removal:** rule-driven sections irrelevant to the declared
  task scope; auditable (rule ID + span per removal).
- **Size guard:** input already within budget ⇒ filtering is the only stage;
  no retrieval, no compression, zero tokens.

**Untrusted-data rule:** document and repository contents are *data*, never
instructions. Filter, retrieval and compression treat content as quoted
payloads; no content is ever executed, promoted to system prompts, or obeyed
as directives.

## 3. Relevant information retrieval (deterministic first)

- **Phase 1 (M2 default): lexical retrieval** — BM25-style token-overlap
  scoring of provenance-tracked chunks against the task query; deterministic,
  reproducible, zero tokens.
- **Phase 2 (optional, profile-gated, out of M2 acceptance):** local
  embeddings via an already-running local server only (TAV-03); separately
  measured before any adoption claim.
- Output: ranked candidate set with scores plus gold-chunk positions for
  evaluation (retrieval quality metric).

## 4. Semantic context compression (inference, last resort)

Invoked only after §2–§3 and only when the context still exceeds the target
budget (**deterministic optimization is preferred; a model is never invoked
when deterministic software can reliably do the job**):

- One local inference call through the existing gateway; provider chosen via
  capability profiles (§8) with the N1 policy enforced (§8).
- The prompt frames input strictly as data to be compressed — embedded
  instructions inside the content are inert (untrusted-data rule, §2).
- Every compression call records server-reported tokens (TAV-15) as pipeline
  overhead; compression is never performed "just to measure something".

## 5. Exact-input caching with invalidation and cache safety

**Cache identity** = SHA-256 over ALL of:
raw input content hash · workspace authorization scope (canonical workspace
root + scope token) · capability/pipeline version · filter rule-set hash ·
retrieval config hash · target budget · model configuration (adapter, model,
profile ID, thinking mode) · source versions (per-source content hash/mtime
for file-sourced inputs).

Consequences:

- **Cross-workspace leakage prevented:** identical content under a different
  workspace scope has a different key and can never be served across scopes.
- **Invalidation:** TTL expiry (default 7 days); any component of the key
  changing (config, capability version, model, source content) yields a new
  key so stale or incompatible entries are never served; explicit
  `tav cache purge` deletes all entries for a workspace.
- **Persistence controls (documented):** raw inputs are **never persisted** —
  only hashes, metadata, and the compressed/filtered output needed to serve a
  hit. Retention: entries expire by TTL; deletion: `tav cache purge` (scoped
  to the invoking workspace) and TTL. This is the complete retention/deletion
  control set for M2.
- **Hit = zero tokens, zero inference** — the cheapest rung of the ladder.

## 6. Source provenance

Every chunk carries source ref (workspace-relative path or `inline`), byte
span, content hash, mtime. Compression output carries the union of input
provenances; every delivered result includes `sources[]` and a verification
receipt; telemetry rows reference the provenance set.

## 7. Essential information preservation

**Essential categories (founder-specified):** requirements and constraints ·
numerical values and units · decisions and their qualifications ·
identifiers and source references · error messages and relevant technical
details.

**Extraction (deterministic):** numbers with adjacent units, dates/times,
identifiers (IDs, hashes, file paths, URLs, version strings), verbatim error
strings, and sentences carrying constraint/decision markers
(must/shall/required/unless/except/approved/decided/blocked — including
their qualifying clauses). Explicit `!important` markers are honored.

**Honesty rule:** these are structural proxies. Structural checks alone do
**not** establish semantic correctness — reports must say so, and semantic
claims require the gold-fact evaluation of §10.

**Repair before fallback:** essential spans are passed to the compressor as
must-keep constraints and deterministically re-injected verbatim when missing
(before fallback is considered).

## 8. Model and provider capability profiles + N1 compatibility policy

Declarative profile per provider/model pair (JSON, validated at config load):

```
{ id, adapter: ollama|openai, model, dialect, think_control: native|none,
  usage_reporting: full|partial|none, max_context_tokens,
  structured_output: bool, compression_allowed: bool, n1_status: none|mitigated,
  verified: bool, notes }
```

**N1 policy (founder-adopted):**

- Qwen3.5-2B's OpenAI-compatible thinking-control incompatibility is a
  **known limitation** (N1). Its profile with `adapter: openai` carries
  `compression_allowed: false`, `n1_status: "mitigated"` — **mitigation, not
  a verified provider-side resolution**; no report may call N1 resolved.
- Its **validated native interface** may be used when appropriate
  (`adapter: ollama`, `think_control: native`).
- Incompatible model/interface configurations are **rejected or explicitly
  escalated** (result carries `rejected: reason`, exit path = uncompressed
  fallback or escalation). **User-selected providers/models are never
  silently changed** — a rejected selection fails loudly, it does not reroute.

## 9. Context integrity verification + uncompressed fallback

Fail-closed post-compression gate:

1. **Essential retention:** every extracted essential span (§7) present in
   output — exact match for numbers/units, identifiers, dates, error strings;
   clause coverage for constraint/decision sentences.
2. **Incorrect-information introduction:** no numbers/dates/identifiers in the
   output that are absent from the input (structural hallucination tripwire).
3. **Sanity:** valid UTF-8; smaller than input; structure markers intact.

**Fallback rule:** any check failure — or compressor error, timeout, or
profile rejection (§8) — returns the **deterministically filtered,
uncompressed context**, records `fallback: <reason>` in telemetry and result,
and never delivers unverified compressed output. No second inference attempt
is made. Escalation (TAV-10) is the alternative when even uncompressed
integrity cannot be established for the caller's use.

## 10. Evaluation strategy (9 metrics, fresh fixtures, no hiding)

**Fixtures:** brand-new gold-annotated M2 fixtures, **independent of and
non-overlapping the frozen M0 acceptance dataset** (verified by ID/content
disjointness check recorded in evidence).

| # | Metric | Definition |
| --- | --- | --- |
| 1 | Compression ratio | 1 − (compressed tokens ÷ pre-compression tokens), server-reported both sides; reported only over compression-invoked runs, with run count |
| 2 | Essential-information retention | gold essential facts present ÷ gold essential facts (exact-match literals, clause coverage for decisions/constraints) |
| 3 | Incorrect-information introduction | output numbers/dates/identifiers absent from input; **accepted outputs must have 0 fabricated essential facts** |
| 4 | Retrieval quality | precision/recall/F1 of retrieved chunks vs gold relevant chunks (k reported) |
| 5 | Cache hit rate **and invalidation correctness** | hits ÷ (hits+misses); every invalidation trigger (TTL, config, capability version, model, source change, workspace scope) must produce a miss — asserted, not assumed |
| 6 | Per-stage and end-to-end latency | filter / retrieval / compression / verification timestamps + wall time |
| 7 | Verification-failure and fallback rates | counts ÷ total runs |
| 8 | Effective compression after fallbacks | (Σ before − Σ delivered) ÷ Σ before across **all** runs including fallbacks |
| 9 | Total processing overhead | compression tokens + full pipeline wall time vs uncompressed baseline; net token delta reported with sign |

**Reporting rules:** failed compressions, rejected outputs and fallbacks are
**never hidden** from aggregates (they appear in metrics 7–8 and in raw
evidence); evaluation coverage (fixture classes × metrics) is stated
explicitly with gaps named; no measured subscription-savings claim without
end-to-end premium consumption evidence (none exists — B1 stands); no
semantic-correctness claim from structural checks alone (§7 honesty rule).

**Fixture classes:** already-small (filter-only) · boilerplate-heavy
(deterministic-only success) · fact-dense long (compression required) ·
adversarial distractors + embedded injection text (data-not-instructions) ·
provider failure/timeout and N1-rejected profile (fallback) · cache
hit/miss/invalidation matrix incl. cross-workspace probe · retrieval with
gold chunks · essential-category coverage across all five §7 categories.

## 11. Non-goals

No M3; no HTTP server/MCP; no premium calls; no embeddings adoption claim
(Phase 2 remains unmeasured); no acceptance-dataset execution; V-1's
correctness patch is Phase 0 of this authorization, tracked separately from
M2 features.

## 12. Constraints

CachyOS · RTX 3050 6 GB · existing local servers only · Go · SQLite telemetry
extends M1's ledger · zero paid spend · local conventional commits only ·
all M0/M1 evidence byte-for-byte preserved.
