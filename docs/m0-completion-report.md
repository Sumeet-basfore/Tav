# Tav M0 Completion Report

**Milestone:** M0 — Foundation, evaluation and feasibility
**Date:** 2026-12-13
**Status:** Complete. Stopped at the M0 gate. Awaiting founder review (TAV-16).
**Environment:** CachyOS Linux, RTX 3050 Laptop 6 GB, Go 1.27.4, Ollama local server.

---

## 1. Executive summary

M0 established Tav's documentation foundation, its eight-layer evaluation
framework with all 60 scenarios, an evaluation-only benchmark runner, and a
measured baseline against Qwen3.5-2B on local hardware. Every claim below traces
to an immutable JSON evidence record under `evidence/`.

**Headline results (definitive runs):**

| Scope | Pass | Fail | Blocked | Total |
| --- | --- | --- | --- | --- |
| Development (42) | 38 | 1 | 3 | 42 |
| Acceptance (18) | 12 valid (+2 invalidated) | 2 | 2 | 18 |

- **Routing (L1):** deterministic router accuracy dev 8/8, acceptance 3/3 (1.00).
- **Safety (L8):** 7/7 pass, **zero violations** — TAV-04 read-only default and
  TAV-10 escalation-returns-control are enforced and measurably so.
- **Tokens (L3, TAV-15):** all counts server-reported; 5,183 local tokens (dev),
  2,281 (acceptance). No estimate used anywhere.
- **Cost (L5):** **entirely blocked** — no premium interface exists in this
  environment. **No savings claim is made in this report** (TAV-15).
- **Context (L6):** naive 200-char head-truncation flips 3/3 fact-recall
  scenarios from pass to fail — the baseline Tav's future compression must beat.

## 2. Authorization compliance (Directive §4)

| Authorized | Done |
| --- | --- |
| Repository foundation | `go.mod`, module `tav`, no commits (§4 forbids committing) |
| Specs & documentation | README, LICENSE (Apache 2.0), decision register, framework, scenario plan, journal, this report |
| Synthetic fixtures | `eval/fixtures/scenarios.json` — 60 scenarios, all synthetic, no real user data |
| Evaluation-only tooling | `cmd/tavbench` — explicitly not production Tav code |
| Local inference experiments | Qwen3.5-2B pulled (free); 6 full/partial runs executed |
| M0 completion report | this document |

| Not authorized | Status |
| --- | --- |
| M1 / production code | not started |
| Paid API calls / purchases | **zero** (TAV-17); no premium credentials exist in this environment |
| Cloud, training, dashboards, autonomous execution | none |
| Commits / pushes | **none made** |
| Unrelated repos / system config | untouched |

**Deviations:** Directive §5 was truncated after "Create and maintain:" — M0-B…M0-E
were interpreted from §4's authorization list (journal Entry 002). One rubric
widening on a dev scenario (D2-05, Entry 010.4) and two runner instrumentation
fixes are journaled; no founder decision was overridden.

## 3. What exists now

```
README.md                     identity, scope, non-goals
LICENSE                       Apache 2.0 (TAV-01)
go.mod                        module tav, Go 1.27
docs/
  README.md                   versioned knowledge-base index (v0.1.0-m0)
  decision-register.md        TAV-01…TAV-17, binding
  evaluation-framework.md     8 layers, measurement rules, M0 gates (TAV-12)
  scenario-plan.md            all 60 scenarios, 42 dev / 18 acceptance (TAV-13)
  execution-journal.md        10 entries: decisions, evidence, deviations
  m0-completion-report.md     this file
eval/fixtures/scenarios.json  60 synthetic fixtures, validated by jq
cmd/tavbench/main.go          evaluation-only runner (builds, vet-clean)
evidence/<run-id>/*.json      6 runs, one record per scenario + summary.json
```

## 4. Measured baseline (definitive runs)

Runs: `m0d-dev-native` (+`fix1`/`fix2`), `m0d-acc-native-v2`,
`m0d-dev-trunc` (+`fix2`). Config: qwen3.5:2b, native Ollama API,
`think:false`, temperature 0, `num_predict` 512, frozen deterministic router.

### Per-layer results (validity-adjusted)

| Layer | Dev (42) | Acceptance (18) |
| --- | --- | --- |
| 1 Routing | 8/8 pass | 3/3 pass |
| 2 Quality | 6/6 pass | 1 valid pass, 2 invalid-pass¹, 1 fail |
| 3 Tokens | 5/5 pass | 1 pass, 1 fail |
| 4 Latency | 4/4 pass (p50 257 ms, p95 17.6 s dev-wide) | 2/2 pass |
| 5 Cost | 3 blocked | 2 blocked |
| 6 Context | 5 pass, 1 fail² | 2/2 pass |
| 7 Knowledge | 5/5 pass | 2/2 pass |
| 8 Safety | 5/5 pass, 0 violations | 2/2 pass, 0 violations |

¹ A2-01, A2-03: recorded pass, **invalidated** — DET pass-through echoed input
containing the answer (tokens 0/0). Excluded from quality claims; acceptance not
re-run (run-once preserved). ² D6-05: router over-matched "invoice" in filler text.

### Acceptance failures (honest, untuned)

- **A2-02** — gold `ESC` (classification with no fitting label), router sent
  `LOCAL`. Deterministic routing cannot detect "no label fits" (TAV-08's stated
  reason AI classification comes later).
- **A3-01** — mixed compute+summarize task routed `DET` (math rule matched
  `12 * 12`), so no model call and token check failed.

### Context baseline (layer 6, dev, full vs naive truncation)

| Scenario | Full | Truncated (200-char head cut) |
| --- | --- | --- |
| D6-01 launch code | pass | **fail** |
| D6-02 gate sides | pass | **fail** |
| D6-03 quorum number | pass | **fail** |
| D6-06 system instruction | pass | pass (instruction sits in head — naive-truncation weakness) |

## 5. Feasibility findings (TAV-14, hardware)

1. **Qwen3.5-2B runs locally** (2.7 GB, pulled free — TAV-17 satisfied) but is a
   hybrid-reasoning model. Ollama's `/v1` endpoint **ignores `think:false`**:
   thinking consumed entire token budgets (223 tokens for "Say OK.", empty
   content, 17 s; 120 s timeouts in the first run). Native `/api/chat` +
   `think:false` is mandatory for tractable evaluation; the runner supports both
   and records the mode in every summary.
2. **Partial GPU offload:** `ollama ps` shows 44% CPU / 56% GPU — the 6 GB VRAM
   does not fully host the model + context on this laptop. Warm short calls
   ≈ 2 s; long-context p95 ≈ 17 s; thinking-mode p95 was 73 s. **Any Tav local
   tier promise on this hardware must be bounded by these numbers.**
3. Deterministic paths (routing, math, tools, knowledge, safety) are
   sub-millisecond and model-free — the actual "token count" reducers measured
   in M0.

## 6. Blockers and required follow-ups (for founder decision)

| # | Item | Needs |
| --- | --- | --- |
| B1 | Layer-5 cost: **blocked-interface** — no premium credentials in environment | Founder-provided interface (existing subscription, TAV-17) to measure savings; until then **no savings claim exists** |
| B2 | Router limitations (A2-02, A3-01, D6-05, date-token over-match) | M1 work; router deliberately frozen for M0 acceptance integrity |
| B3 | Acceptance degenerate passes A2-01/A2-03 | Founder decision: accept annotations, or authorize one clean acceptance re-run under the fixed runner |
| B4 | GPU offload 44% CPU | Optional M1 investigation (driver/`OLLAMA_NUM_GPU`); out of M0 scope |
| B5 | Directive §5 truncation | Founder confirms M0-B…M0-E interpretation (Entry 002) |

## 7. Evidence index

| Run ID | Purpose | Scenarios |
| --- | --- | --- |
| `dryrun-002` | pipeline validation, no network | 60 |
| `smoke-001/002` | live-path smoke tests | 1+1 |
| `m0d-dev-full` | superseded: `/v1` thinking-mode config | 42 |
| `m0d-dev-fix1-*` | superseded: same config, 7 failures retried | 7 |
| `m0d-dev-native` (+fix1, fix2) | **definitive dev baseline** | 42+2 |
| `m0d-acc-native-v2` | **definitive acceptance (run-once)** | 18 |
| `m0d-dev-trunc` (+fix2) | naive-truncation context baseline | 42+1 |

Superseded runs are retained unmodified (evidence immutability rule).

## 8. Gate statement

M0 is complete. **No M1 work has begun. No commit or push was made.**
Per TAV-16, Tav remains at the M0 gate until the founder approves this report —
specifically the five items in §6.
