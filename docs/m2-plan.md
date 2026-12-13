# Tav M2 Implementation Plan

**Version:** 0.1.0-m2 · **Status:** AUTHORIZED — M2 Authorization
(founder, 2026-12-14). Spec and plan updated before implementation
(authorization boundary). Ends at the M2 completion report and founder gate.

---

## 1. Phases

| Phase | Work | Exit check |
| --- | --- | --- |
| P0 | Update spec (v0.2.0-m2) + this plan; commit | this commit pair |
| P1 | **M1 corrective patch (V-1):** extract verification distinguishes missing / null / empty / wrong-type; required fields reject null; optional (`name?`) fields permit schema-declared null; typed field errors; gateway injection point for status tests; positive + negative regression tests | `go test` green; original validation evidence untouched; patch committed separately with checkpoint relationship recorded |
| P2 | Capability profiles: load/validate JSON, N1 constraint (openai+qwen compression rejected, never silently rerouted), `n1_status: mitigated` | profile unit tests: reject, escalate, no-silent-switch |
| P3 | Deterministic core: boilerplate rules, dedup, scope filter, provenance attach, essential-span extractor (five §7 categories) | unit tests incl. injection-content-is-data |
| P4 | Lexical retrieval (BM25-style) with deterministic ranking | retrieval unit tests + gold-chunk ranking fixture |
| P5 | Cache: identity over all specified components, TTL, workspace scoping, purge, no raw-input persistence | invalidation matrix tests + cross-workspace leakage test + "raw input absent from store" assertion |
| P6 | Pipeline: size guard → filter → retrieve → (budget exceeded? compress via allowed profile) → verify → repair → fallback; CLI `tav optimize` + `tav cache purge`; telemetry rows | pipeline unit tests (mock gateway): fallback on verify fail, on provider error, on profile rejection; CLI exit-code tests |
| P7 | Fresh M2 fixtures (gold-annotated, disjoint from M0) + evaluation runner computing all 9 metrics with coverage report | runner dry-run green; disjointness check recorded |
| P8 | Execute evaluation, write evidence; M2 completion report; RTM §I; journal; README status | gate deliverables complete → **stop** |

## 2. Test strategy

- **Unit:** field-error taxonomy (missing/null/empty/type × required/
  optional); essential extractor over all five categories; filter rules;
  retrieval ranking determinism; cache key sensitivity (each identity
  component changes the key) and each invalidation trigger; profile N1
  rejection without reroute; fallback reasons on every failure path.
- **Mock-backed:** pipeline with fake gateway — verify-fail → fallback,
  provider error → fallback, timeout → fallback, compression success →
  verified delivery; zero fabricated facts enforced on accepted outputs.
- **Real local e2e (no cost):** `tav optimize` against live Ollama on
  fact-dense input (native adapter), N1-rejected profile run (openai+qwen →
  loud rejection), cache hit on second run (zero tokens).
- **Evaluation (P7–P8):** nine metrics over fresh fixtures; aggregates include
  every failure/fallback; coverage table emitted; disjointness from M0
  recorded.
- **Preservation checks:** `git status` clean across `evidence/` M0 and M1
  dirs after every phase; frozen acceptance dataset never executed.

## 3. M2 acceptance gate (deliverables, then stop)

1. M2 completion report: metrics 1–9 with raw evidence links, coverage
   statement, failure/fallback disclosure, N1 mitigation-vs-resolution
   wording, zero-fabricated-essential-facts result for accepted outputs.
2. Test evidence: full `go test` log + evaluation evidence directory.
3. Resource measurements: latencies, token overhead, cache behavior.
4. Known limitations and unresolved requirements (carried RTM C/N items).
5. Stop at founder review gate: no M3, no push, no merge, no paid spend.

## 4. Preservation

M0 (252 files), M1 e2e (11), real-world exercise (16) and the frozen
acceptance dataset remain byte-identical; the V-1 patch builds on the
accepted M1 checkpoint without rewriting it (recorded in journal + commit
bodies).
