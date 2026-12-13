# Tav M1 Implementation Plan, Test Strategy and Acceptance Gate

**Version:** 0.2.0-m1 · **Status:** AUTHORIZED — reflects the ten scope
amendments (founder, 2026-12-14); supersedes v0.1.0-m1 before production
implementation (amendment 10). Implementation proceeds independently through
the phases below; the milestone ends at the M1 review gate.

---

## 1. Implementation phases

Each phase ends in reviewable conventional commits. Nothing in any phase may
modify `evidence/` M0 records or execute the acceptance dataset.

| Phase | Work | Exit check |
| --- | --- | --- |
| P1 | Amend spec + plan (A10), commit | this commit pair |
| P2 | Scaffold: module, config loading + `Validate()` | config unit tests green |
| P3 | Inference gateway + both adapters (A6) | adapter contract tests (httptest, provider-divergent fixtures incl. missing usage) green |
| P4 | Permissions: containment, read-only, symlink skip, no-shell (A8) | boundary unit tests + source-scanning no-`exec.Command` test green |
| P5 | Deterministic routing V1 + R-REG-01…04 (A4, A5) | router unit tests green; M0 evidence untouched (`git status` on `evidence/`) |
| P6 | Three capabilities (A2) | mock-gateway tests for summarize/extract; deterministic search tests green |
| P7 | Output verification + SQLite telemetry (A3, A7) | verify unit tests; telemetry row tests incl. NULL-usage representation |
| P8 | CLI wiring: `capabilities`, `run`, `ask`, `telemetry`; exit codes; cancellation/timeouts | CLI unit tests; cancel/timeout behavior tests green |
| P9 | Real end-to-end local execution of all three capabilities (A9) + full test suite | `go test ./...` green; e2e evidence written under `evidence/m1-e2e-*` |
| P10 | M1 completion report, RTM section G, journal, README status; resource measurements | gate deliverables complete → stop |

## 2. Test strategy (amendments 5, 6, 8, 9)

**Deterministic unit tests** — router (incl. R-REG-01…04), config validation,
permissions (traversal, absolute-escape, symlink, read-only), verification
rules, telemetry schema and NULL-usage rows, CLI exit-code mapping.

**Adapter contract tests (no network, httptest)** — each adapter against its
own fixture dialect: Ollama body (`done`, eval counts) and OpenAI body
(`choices`, `usage`); plus an OpenAI fixture **without** `usage` proving
`Reported=false` → `usage_source='unavailable'`. Divergent error statuses map
per-adapter; providers are never assumed identical (A6).

**Mock-backed capability tests** — fake `Gateway` returning canned text, JSON,
empty output, error, and timeout; verify pass/fail and telemetry statuses
without any model.

**Real end-to-end local execution (A9)** — all three capabilities against the
live local Ollama server (native adapter) in one run; `text.extract` also
exercised through the OpenAI-compatible endpoint of the same server to prove
both adapters against real behavior. Each run writes an evidence JSON
(capability, mode, adapter, model, input reference, output, usage, latency,
verification status). Zero paid calls.

**Regression** — no acceptance-split execution ever (B3); M0 evidence files
never written to (asserted by clean `git status evidence/` after P5–P9).

## 3. Acceptance gate — M1 review deliverables (founder-specified)

| # | Deliverable | Source |
| --- | --- | --- |
| G1 | M1 completion report | `docs/m1-completion-report.md` (P10) |
| G2 | Test evidence | `go test` log + e2e evidence under `evidence/m1-*` |
| G3 | Resource measurements | binary size, e2e latencies, token counts, peak RSS, `ollama ps` during run |
| G4 | Known limitations | report section (incl. adapter divergences observed, router bounds) |
| G5 | Unresolved requirements | report section, cross-referenced to RTM carry-forward (C1–C8 + A-amendments) |

Gate rule: implementation stops at the gate; **paid API expenditure, pushes,
merges and M2 implementation remain prohibited**; founder approval is required
to proceed beyond.

## 4. Preserved verification requirements

Carried unchanged from RTM §F: C1 (SQLite — partially satisfied by telemetry;
knowledge persistence still deferred per A1), C2 (`tav serve` deferred per A1),
C3 (R-REG — implemented here as tests), C4 (full-context feasibility, before
any compression work), C5 (layer-5 pending interface), C6 (acceptance rerun
unauthorized), C7 (unexecuted experiments never claimed), C8 (TAV-08 phase 2).
