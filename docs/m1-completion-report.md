# Tav M1 Completion Report

**Date:** 2026-12-14
**Status:** M1 implementation complete per the Implementation Authorization
(A1–A10). **Stopped at the M1 review gate — awaiting founder approval.**
**Prohibitions honored:** no paid API expenditure, no push, no merge, no M2
work; acceptance dataset untouched (0 modified paths under `evidence/` M0 runs).

---

## 1. What was built

CLI-only `tav` binary (A1) with three production capabilities (A2):

| Component | Locus | Amendment |
| --- | --- | --- |
| Configuration loading + `Validate()` | `internal/config` | A3 |
| Inference gateway: independent Ollama-native and OpenAI-compatible adapters | `internal/inference` | A3, A6 |
| Deterministic routing V1, bounded to registered capabilities, escalates otherwise | `internal/router` | A4 |
| Read-only workspace: containment, symlink re-checks, bounded reads, no shell | `internal/permission` | A8 |
| `text.summarize`, `text.extract`, `files.search` | `internal/capability` | A2 |
| Output verification (`verify_failed` never reported as ok) | `internal/verify` | A3 |
| SQLite execution telemetry, explicit unavailable-usage representation | `internal/telemetry` | A3, A7 |
| `tav capabilities\|run\|ask\|telemetry`; exit codes 0/2/3/4; cancellation + timeouts | `cmd/tav` | A1, A4, A8 |

Amendment 10 satisfied: spec and plan were amended (commits `529e3c6`,
`7152e0b`) **before** any production code.

## 2. Test evidence (G2)

- **`go test ./... -count=1`: exit 0** — 0 failures across 8 packages
  (full log: `evidence/m1-e2e-001/go-test.log`, 105 RUN / 58 PASS / 0 FAIL,
  8 `ok` package lines).
- **Deterministic unit tests:** config validation matrix; router verb/NL/bounds;
  permissions (traversal, absolute, symlink file, symlinked dir, size bound,
  walk skips); verification (fences, missing/empty fields, path bounds);
  telemetry NULL-usage semantics; CLI exit-code and payload matrix.
- **R-REG-01…04 regression tests** (`internal/router/router_test.go`):
  no-fit tasks escalate; mixed tasks escalate; filler nouns do not route;
  date/version tokens never influence routing. **M0 evidence untouched**
  (`git status` on M0 evidence dirs: 0 modified).
- **Adapter contract tests** (httptest, no network): both dialects parsed;
  absent `usage` → `Reported=false`; per-provider error mapping to the same
  `ErrProvider` with adapter identity; context cancellation honored by both.
- **Mock-backed capability tests:** canned gateway responses, error paths,
  cancellation before walk, deterministic search over a temp workspace.
- **No-shell invariant:** source scan proves no `exec.Command`/`os/exec` in
  production code.

## 3. Real end-to-end local execution (A9)

Seven runs against the live local server (`evidence/m1-e2e-001/e2e-*.json`),
all with server-reported usage where a model was called:

| Run | Capability | Adapter/model | Exit | Status | Usage | Latency |
| --- | --- | --- | --- | --- | --- | --- |
| e2e-01 | files.search | none | 0 | ok | not_applicable | 4 ms |
| e2e-02 | text.summarize | native / qwen3.5:2b | 0 | ok | reported 55/21 | 472 ms |
| e2e-03 | text.extract | openai / qwen3.5:2b | 4 | **verify_failed** | reported 62/1024 | 20.9 s |
| e2e-04 | ask → escalate | none | 3 | escalated | not_applicable | 0 ms |
| e2e-05 | ask → summarize | native / qwen3.5:2b | 0 | ok | reported 54/22 | 509 ms |
| e2e-06 | text.extract | native / qwen3.5:2b | 0 | ok | reported 64/19 | 474 ms |
| e2e-07 | text.extract | openai / llama3.2:3b | 0 | ok | reported 71/14 | 6.4 s |

All three capabilities validated through real local execution; both adapters
validated against real endpoints. e2e-03 is a **preserved failure**, not a
gap — see §4. Telemetry: 10 rows, one per invocation, in
`evidence/m1-e2e-001/telemetry.db`.

## 4. Known limitations (G4)

1. **OpenAI-dialect reasoning divergence (observed, reproduced):** Ollama's
   `/v1` endpoint ignores think-control, so hybrid-reasoning qwen3.5:2b fills
   *any* bounded budget with reasoning before producing content (observed at
   512 **and** 1024 tokens; `finish_reason=length`, empty content). Result:
   `text.extract` via the OpenAI adapter against this server+model fails
   verification (e2e-03) — surfaced honestly, never as success. The native
   adapter (`think:false`) and non-reasoning models are unaffected (e2e-06/07).
2. **NL router is verb-bounded by design:** only the three registered
   capabilities can be named; anything else escalates (A4). Multi-intent or
   oddly phrased tasks escalate rather than partially execute (R-REG-02).
3. **NL payload stays explicit:** `tav ask` routes by task text but requires
   `-input`/`-input-file`/`-pattern` — Tav does not infer file targets from prose.
4. **Single-workspace, CLI-only:** no `tav serve`, no knowledge persistence,
   no MCP (deferred by A1).
5. **Latency variance:** native calls ~0.5 s warm; the reasoning-model
   `/v1` path reached 20.9 s. Resource figures are single-run samples.

## 5. Resource measurements (G3)

| Metric | Value | Source |
| --- | --- | --- |
| Binary size | 17,377,875 bytes (≈16.6 MiB) | `evidence/m1-e2e-001/binary-size.txt` |
| Peak RSS of `tav` (sampled, 50 ms) | 15,196 KB | e2e-02 record |
| Native warm latency (summarize/extract/NL) | 472 / 474 / 509 ms | e2e-02/06/05 |
| OpenAI-dialect latency (qwen / llama) | 20,870 ms / 6,407 ms | e2e-03 / e2e-07 |
| Model footprint during run | llama3.2:3b 2.6 GB, 100% GPU, ctx 4096 | `ollama-ps-during.txt` |
| Test suite | exit 0, 105 RUN / 0 FAIL | `go-test.log` |

## 6. Unresolved requirements (G5)

Carried from RTM §F plus M1 outcomes:

| ID | Requirement | M1 status |
| --- | --- | --- |
| C1 | SQLite persistence | **Satisfied as amended by A1** (execution telemetry); knowledge store deferred by founder amendment |
| C2 | `tav serve` | Deferred by founder amendment A1 |
| C3 | R-REG-01…04 | **Implemented and green** (regression tests) |
| C4 | Full-context feasibility | Unverified (B4) — required before any compression work |
| C5 | Layer-5 savings measurement | Blocked pending premium interface (B1) |
| C6 | Acceptance dataset re-execution | Not authorized (B3) — untouched in M1 |
| C7 | Unexecuted M0 experiments | Never claimed (register no-claim rule) |
| C8 | TAV-08 AI classification | Deferred, founder-scheduled |
| N1 | OpenAI-dialect reasoning divergence (§4.1) | Open: needs a provider-side think control or a non-reasoning model policy for `/v1`-style endpoints |

## 7. Compliance and gate statement

Commits this milestone: amended docs (2), implementation (8), artifact ignore,
budget fix, e2e evidence, telemetry db — all conventional, local, on
`Sumeet-basfore/feat/m0-foundation`. No push, no merge, no paid calls, no M2
code, no acceptance execution, no M0 evidence modified.

**M1 review gate:** report, test evidence, resource measurements, known
limitations and unresolved requirements delivered. **Stopping here — awaiting
founder approval before anything beyond M1.**
