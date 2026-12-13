# Tav M2 Completion Report

**Date:** 2026-12-14
**Status:** M2 implementation complete within the approved authorization.
**Stopped at the M2 founder review gate.**
**Prohibitions honored:** no HTTP server, no MCP, no paid API, no cloud, no
push, no merge, no M3. All prior evidence byte-preserved; the frozen M0
acceptance dataset never executed (disjointness asserted by the runner).

---

## 1. What was built

| Component | Locus | Safeguard |
| --- | --- | --- |
| Capability profiles + N1 policy | `internal/profiles`, `configs/profiles.json` | mitigated ⇒ compression-excluded; rejections name the selection, never reroute |
| Deterministic filter (boilerplate, dedup, blank-collapse) with audited removals | `internal/contextopt/filter.go` | essential content in raw input wins over aggressive filtering (revert path) |
| Provenance-tracked chunks | `provenance.go` | ref/span/hash/mtime on every chunk and result |
| Five-category essential extractor | `essential.go` | structural proxies + honesty rule (no semantic claims) |
| BM25 lexical retrieval (deterministic, zero tokens) | `retrieve.go` | reproducible ranking, ties by index |
| Exact-input SQLite cache | `cache.go` | identity over input/workspace/version/filter/retrieval/budget/model/source; TTL, scoped purge, **no raw inputs stored** |
| Fail-closed pipeline | `pipeline.go` | size guard → retrieve → compress last → verify → repair → uncompressed fallback; prompt-echo rejection |
| CLI `tav optimize` + `tav cache purge` | `cmd/tav` | fallback/rejected recorded as telemetry status, never hidden |
| 9-metric evaluation runner + fresh fixtures | `cmd/tavm2eval`, `eval/m2-fixtures` | disjointness + zero-fabrication gates (exit 1) |

Phase order honored: spec/plan updated (commits `9646b5f`, `a422841`) before
any implementation; V-1 patch landed separately first (`66c91ff`, checkpoint
relationship recorded in journal 019).

## 2. Test evidence

- **`go test ./... -count=1`: exit 0, 10 packages** — including: cache-key
  sensitivity across all 8 identity components; cross-workspace leakage guard;
  TTL expiry (injected clock); no-raw-input store assertion; every fallback
  path (verify-fail, provider error, timeout, profile rejection) with
  no-silent-reroute proof; prompt framing as untrusted data; V-1 taxonomy;
  CLI hit/purge/N1-rejection.
- **Evaluation run 002 (definitive; 001 retained as pre-fix iteration):**
  13 runs over 11 fresh fixtures, `evidence/m2-eval-002/`.
- **Live CLI e2e (`evidence/m2-e2e-001/`):** real compression
  (216→75 reported tokens, verified), zero-token cache hit, loud N1
  rejection (exit 0, uncompressed delivery), workspace-scoped purge.

## 3. The nine metrics (run 002 — failures and fallbacks included)

| # | Metric | Result |
| --- | --- | --- |
| 1 | Compression ratio (server basis, 5 compression runs) | mean **0.666** (0.440–0.844) |
| 2 | Essential-information retention (gold facts) | **27/27 = 1.00** |
| 3 | Incorrect-information introduction | **0** entities; **0 fabricated on accepted outputs (gate: PASS)** |
| 4 | Retrieval quality (P/R/F1@5) | mean F1 **1.00** over 13 scored runs — *inflated by single-chunk fixtures (see §5)* |
| 5 | Cache hit rate / invalidation correctness | hit rate 0.154 (2 hits, 11 misses); **5/5 invalidation probes passed** (identical→hit; budget/input/workspace/source-change→miss) |
| 6 | Latency | compress stage total 8.0 s; wall avg 646 ms, max 2,290 ms (run 002; run 001's cold max was 18.8 s) |
| 7 | Verification-failure / fallback rates | verification failures 2/13 (0.154); **all-reason fallbacks 4/13 (0.308):** 2 verification, 1 provider_error, 1 profile_rejected |
| 8 | Effective compression after fallbacks (estimate basis, all runs) | **0.379** (1,589 → 987 est. tokens delivered) |
| 9 | Total processing overhead | compression call tokens 1,434; wall 8.4 s; **net token delta −832 (NEGATIVE — reported as-is)** |

**Gates:** zero fabricated essential facts on accepted outputs ✅ ·
disjoint from M0 ✅ (shared IDs: 0, shared inputs: 0) · expectations 11/13.

**Expectation misses (not hidden):**
- **M2-04** — model echoed the prompt scaffolding instead of compressing;
  caught by size check, then by the explicit prompt-echo rejection added as a
  correctness fix (a partial echo could otherwise pass the size check).
  Fallback delivered uncompressed context.
- **M2-09** — compression paraphrased two gold spans (repaired verbatim by
  the repair stage) but a slash-rephrase (`tokens/tenant`) tripped the
  conservative introduced-entity check → fail-closed fallback. Correct
  behavior: better uncompressed than uncertain.

## 4. Resource measurements

Binary 17,524,437 B (≈16.7 MiB) · model qwen3.5:2b 2.4 GB, 100% GPU ·
compression wall 0.65 s avg in run 002 (18.8 s cold max in run 001) ·
deterministic stages ≤1 ms · cache hit adds ~0 ms and zero tokens.

## 5. Known limitations

1. **One-shot token economics are net-negative** (metric 9: −832): compression
   costs tokens to save context tokens; the win materializes on **cache hits**
   (zero-token repeats), not single runs. No savings claim is made (B1 stands).
2. **Structural checks only:** retention is substring-exact, fabrication is an
   entity diff; semantic correctness is NOT claimed (spec §7 honesty rule).
3. **Retrieval F1 = 1.00 is weak evidence** — several fixtures are
   single-chunk, making ranking trivial. A harder retrieval fixture set is
   future work.
4. **Conservative verification trips on benign rephrases** (M2-09's
   `/tenant`): a false fallback, never a false pass — accepted trade-off.
5. **Small-model behavior:** prompt echo observed (M2-04); compression quality
   varies across identical settings.
6. **TTL expiry** proven by unit test with injected clock, not by wall-clock
   evaluation; **embedding retrieval** (spec §3 Phase 2) not adopted;
   **premium metrics N/A** (no interface, B1); **N1 remains mitigated, not
   resolved** (qwen via OpenAI dialect excluded from compression).

## 6. Unresolved requirements

Carried unchanged: **N1** (provider-side think control or non-reasoning
policy), **C4** full-context feasibility (B4), **C5** layer-5 pending
interface (B1), **C6** acceptance rerun unauthorized (B3), **C7** no-claim
rule, **C8** TAV-08 phase 2. **Closed this milestone:** V-1 (patched +
regression-tested), M1 corrections S1/S2 (recorded as model-quality notes).

## 7. Compliance and gate statement

Commits this milestone: spec/plan amendment, V-1 patch (separate, checkpoint
recorded), profiles, pipeline, CLI, fixtures/runner, evidence, this report —
all conventional, local, on `Sumeet-basfore/feat/m0-foundation` (65 total).
No push, no merge, no paid calls, no HTTP server, no MCP, no M3 code; M0 (252)
and M1 (11 + 16) evidence files unmodified; acceptance dataset never run.

**M2 review gate:** report, test evidence, measurements, limitations and
unresolved requirements delivered. **Stopping here — awaiting founder
approval.**
