# Tav M1 Implementation Plan, Test Strategy and Acceptance Gate (draft)

**Version:** 0.1.0-m1 · **Status:** PLANNING ONLY — no production code until
the founder approves `m1-spec.md` and this plan (M1 planning authorized
2026-12-14; implementation approval pending).

---

## 1. Implementation phases

Each phase ends in reviewable conventional commits; runs that execute anything
write evidence under `evidence/` like M0 did.

| Phase | Work | Exit check |
| --- | --- | --- |
| P0 | Founder approves spec + plan (recorded in journal) | journal entry |
| P1 | Extract `internal/inference` from `cmd/tavbench`, zero behavior change | build+vet; tavbench dry-run over 60 scenarios identical verdicts to M0 |
| P2 | Router v1 with R-REG-01…04 | unit tests green; defect evidence untouched |
| P3 | SQLite store: schema, TTL/scope knowledge ops, token ledger | migration + CRUD tests green |
| P4 | `tav ask`: routing, execution, escalation contract, read-only gate, ledger writes | integration tests against local Ollama green |
| P5 | `tav serve` (loopback HTTP) — only if founder confirms scope question 2 | endpoint tests green |
| P6 | Regression: tavbench **dev split** (42) vs `m0d-dev-native` baseline | no scenario worse than its M0 verdict; D6-05-class defect fixed via R-REG |
| P7 | M1 completion report + evidence index → M1 gate | report drafted, gate self-check |

## 2. Test strategy

**Unit**
- Router: R-REG-01…04 — new test cases encoding the *required* behavior;
  each must fail against the M0 router logic and pass against router v1.
  Acceptance fixtures themselves are never executed (B3).
- Deterministic handlers, knowledge TTL/scope/expiry, policy gate
  (mutate → blocked; unknown tool → rejected).
- Escalation contract: after `escalated:true` no further call or tool
  execution occurs (TAV-10).

**Integration**
- Binary against the local server (native mode): request → JSON result with
  server-reported tokens; every call produces exactly one `token_ledger` row
  (TAV-15 completeness).
- `knowledge put` → `get` round-trip across process restarts (TAV-07
  persistence proof).

**Regression**
- Dev-split tavbench rerun (P6) compared per scenario against
  `m0d-dev-native` + fix runs. Bar: zero regressions; improvements expected
  only where R-REG applies. **No acceptance-split execution** (B3, RTM C6).

**Safety**
- Layer-8 port: violations = 0 in every run (TAV-04/TAV-10).

**Evidence and claims**
- Every run immutable under `evidence/`; superseded runs retained.
- No report may cite quantization, long-context, or repeated-semantic
  experiments as done (register no-claim rule, RTM C7); no savings number
  without a premium interface (B1, RTM C5).

## 3. Acceptance gate (M1 → founder review)

| # | Gate | Evidence |
| --- | --- | --- |
| G1 | Founder approved spec + plan before any production code | journal entry |
| G2 | `go build`, `go vet`, unit + integration green | CI-style local run log |
| G3 | R-REG-01…04 pass; safety violations = 0 | test output |
| G4 | `token_ledger` complete for every call in every M1 run (TAV-15) | ledger rows vs evidence records, reconciled |
| G5 | Dev-split regression ≥ M0 baseline, no scenario regressed | comparison table vs `m0d-dev-native` |
| G6 | Evidence written for every run; no unexecuted experiment claimed | evidence index + register no-claim check |
| G7 | M1 completion report reviewed by founder; approval required before the next milestone (ID to be assigned, mirrors TAV-16) | founder decision recorded in register |

## 4. Preserved verification requirements (from RTM §F)

Carried unchanged into M1 scope or explicitly deferred with founder consent:
C1 (TAV-07), C2 (TAV-09), C3 (R-REG), C4 (full-context feasibility before any
compression work), C5 (layer-5 pending interface), C6 (acceptance rerun
unauthorized), C7 (unexecuted experiments never claimed), C8 (TAV-08 phase 2).
