# Tav M1 Technical Specification (draft)

**Version:** 0.1.0-m1 · **Status:** PLANNING ONLY
**Authority:** M1 planning authorized by founder 2026-12-14; **production
implementation remains subject to founder approval of this document.**
**Baseline:** M0 accepted with limitations; evidence under `evidence/` preserved.

---

## 1. Goal

The first production slice of Tav: a single local binary that a calling agent
invokes to route a task to a deterministic handler, the local inference server,
or an escalation returned to the caller — with read-only tool execution,
SQLite-backed knowledge, and end-to-end token accounting.

## 2. Non-goals (explicit, founder-bound)

- No AI-based classification (TAV-08 phase 2 — deferred, RTM C8).
- No context compression or retrieval quality claims — full-context
  feasibility is unverified (B4, RTM C4); experiments must come first.
- No premium API calls; no savings reporting (B1, RTM C5).
- No dashboards, cloud, training, autonomous execution (TAV-10, Directive §4).
- No quantization comparisons, long-context experiments, or repeated semantic
  evaluations — all unexecuted in M0 and never claimable without new
  authorization and evidence (register no-claim rule, RTM C7).
- No execution of the acceptance dataset (B3, RTM C6).

## 3. Components

### 3.1 Binary (TAV-09)

One Go binary, `tav`, Linux-first (TAV-05), Apache 2.0 (TAV-01):

| Subcommand | Behavior |
| --- | --- |
| `tav ask --json "<task>"` | Route → execute → print one JSON object: `{route, path, output, tokens:{in,out}, model, latency_ms, escalated, reason}` |
| `tav serve --addr 127.0.0.1:7070` | Optional background HTTP server exposing the same operation; loopback only |
| `tav knowledge get\|put\|list --scope <s>` | Explicit knowledge operations over SQLite |

Escalation contract (TAV-10): `escalated:true` + reason, process/server
returns control immediately — never continues autonomously.

### 3.2 Router v1 (TAV-08, deterministic-first)

Deterministic rules hardened against the **preserved** M0 defects (B2). These
are mandatory regression requirements, each with a unit test in M1:

| ID | Defect of record | Required behavior |
| --- | --- | --- |
| R-REG-01 | A2-02: classification where no option fits | route `ESC`, not `LOCAL` |
| R-REG-02 | A3-01: mixed compute + generation task | must not route `DET` for the whole task |
| R-REG-03 | D6-05: task nouns in filler text ("invoice") | must not trigger handler-less `DET` |
| R-REG-04 | date/version tokens (`03/09/26`, `2026-02-11`) | must not trigger the math rule |

Original defect evidence stays untouched in `evidence/`; validation is via new
unit tests, **not** by rerunning acceptance fixtures (B3).

### 3.3 Inference client (TAV-03)

Shared package `internal/inference`, extracted from `cmd/tavbench` without
behavior change: OpenAI-compatible mode and native Ollama mode
(`think:false`, temperature 0, bounded output). The model is a flag — no
code may hard-code Qwen (TAV-14).

### 3.4 SQLite store (TAV-07)

```
knowledge(id, query_norm, scope, answer, stored_at, ttl_days, source)
token_ledger(id, ts, path, model, tokens_in, tokens_out, latency_ms, ref)
```

Read-only default (TAV-04): the binary writes `token_ledger` for every
inference call and `knowledge` only on explicit `knowledge put`; it executes
no mutating tools.

### 3.5 Token accounting (TAV-15)

Every inference call appends one `token_ledger` row from server-reported
usage. The savings computation path exists but emits nothing while no premium
interface is configured (B1: savings accepted unmeasured).

## 4. Constraints

CachyOS Linux · RTX 3050 6 GB · existing local inference servers only ·
Go · SQLite · zero paid expenditure · evidence written for every run ·
conventional commits on the feature branch, no push/merge.

## 5. Open questions for founder

1. Approve this spec (entry gate for any production code)?
2. Is `tav serve` required in M1, or is CLI-only sufficient for the first slice?
3. Assign the M1→next-gate decision ID (proposed pattern mirrors TAV-16).
