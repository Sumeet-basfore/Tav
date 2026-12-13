# Tav M0 Closeout Review

**Date:** 2026-12-14
**Checkpoint:** commit `5656a1b` — accepted as the M0 baseline for this review.
**Scope:** blockers B1–B5, evidence preservation, traceability, founder gate.
**Status:** Complete. Stopped at the founder review gate. No M1 work, no push,
no merge to `main`, no paid expenditure.

---

## 1. Checkpoint acceptance (verified)

| Check | Result |
| --- | --- |
| HEAD == `5656a1b`, working tree clean | ✓ (0 modified paths) |
| `go build ./...` + `go vet ./...` at this commit | ✓ green |
| Fixtures: 60 total / 42 dev / 18 acceptance / 60 unique IDs | ✓ jq re-verified |
| Evidence inventory | 252 JSON files, 18 run dirs, 4 evidence commits |
| Evidence untouched since commit | ✓ `git status` clean; no evidence file modified |
| M0 knowledge base complete | README, register v1.0, framework, plan, journal (12 entries), completion report |

## 2. Directive discrepancy (recorded, not silently resolved)

The instruction references a "previously issued M0 Closeout Review directive."
**It does not exist in any reachable source:** searched the repository
(`rg closeout` → only unrelated `Gamp` project hits), `~/.agents/AGENTS.md`
(no match), and the session archive (only the current message matches). This
review therefore executes the scope stated verbatim in the 2026-12-14 message:
cover B1–B5, preserve evidence, commit verified units, produce this report and
the traceability matrix, stop at the gate. If a fuller directive text exists
elsewhere, founder should supply it and the delta will be reviewed as an
addendum — nothing in this review pre-empts it.

## 3. Blocker dispositions

### B1 — Layer-5 cost: blocked-interface
**Re-verified 2026-12-14:** zero premium credentials in environment
(`env` scan for `OPENAI_/ANTHROPIC_/GEMINI_/OPENROUTER_/GROQ_/XAI_/DEEPSEEK_`
→ 0 matches); all five cost scenarios (D5-01/02/03, A5-01/02) recorded
`blocked` in definitive runs; completion report contains an explicit
"No savings claim" statement (2 corroborating passages).
**Disposition: Blocked — founder decision required.** Options: (a) provide an
existing-subscription interface (TAV-17-permitted) so layer 5 can be measured
in a follow-up run, or (b) accept M0 closing with cost reduction unmeasured.
No savings number exists anywhere in the M0 record, by design.

### B2 — Router limitations (TAV-08 boundary)
**Re-verified from definitive evidence:**

| Scenario | Route | Gold | Verdict | Mechanism |
| --- | --- | --- | --- | --- |
| A2-02 | LOCAL | ESC | fail | deterministic router cannot detect "no label fits" |
| A3-01 | DET | LOCAL | fail | math rule matched `12 * 12` in a mixed task |
| D6-05 | DET | LOCAL | fail | "invoice" rule matched filler text (now recorded as `pass_through_no_handler`, no fake answer) |

Also logged: date-like tokens (`03/09/26`, `2026-02-11`) trigger the math rule
(A2-01/A2-03 misroutes, whose content-checks then passed degenerately — see B3).
**Disposition: Documented, deferred to M1.** The router was deliberately frozen
to preserve acceptance run-once integrity; no tuning against acceptance data
occurred. These are the input for M1's routing work (TAV-08 phase 2).

### B3 — Acceptance degenerate passes (A2-01, A2-03)
**Re-verified:** for both scenarios `tokens_in=0, tokens_out=0` and
`output == input` byte-for-byte (echo confirmed against fixtures) — the DET
pass-through answered with the raw input, which contains the answer. The runner
was fixed afterwards (`pass_through_no_handler`), but acceptance was **not**
re-run (run-once preserved; original evidence untouched).
**Disposition: Decision required.** Option (a): accept the report's validity
annotation — both are excluded from quality claims (12 valid pass / 2 fail /
2 blocked stands). Option (b): authorize exactly one clean acceptance re-run
under the fixed runner (zero cost, same frozen router/fixtures, new run ID,
originals retained). Recommendation: (a) — it preserves the run-once property
the framework exists to protect; the two scenarios' information content is
already captured.

### B4 — GPU offload (44% CPU during runs)
**Re-measured 2026-12-14:** with `qwen3.5:2b` freshly loaded,
`ollama ps` reports **100% GPU** (2.4 GB, context 4096). The earlier 44% CPU /
56% GPU reading (journal 009) was captured mid-run under load and did not
reproduce at idle-load. Both readings stand as recorded observations; the
in-run figure likely reflects transient memory pressure or sampling during
prefill. Environment now: 994 MiB / 6144 MiB used, 26% GPU util (desktop).
**Disposition: Observation updated; optional M1 investigation** if in-run
latency (p95 17.6 s) matters — out of M0 scope, no action required to close M0.

### B5 — Directive §5 truncation (M0-B…M0-E interpretation)
Interpretation recorded in journal Entry 002 on 2026-12-13 and never deviated
from: M0-B framework, M0-C fixtures+runner, M0-D experiments, M0-E report.
All four phases delivered and are traceable in the matrix (§D).
**Disposition: Confirmation requested** — founder signs off that the
interpretation matches intent, or names the delta for an addendum review.

## 4. Evidence preservation statement

All original benchmark evidence is preserved byte-for-byte: 252 JSON files
committed in four dedicated commits (`1b711f5`, `3b9707f`, `13a4e66`, `22ef554`)
and unmodified since (`git status` clean at review time). Superseded runs
(`m0d-dev-full`, `m0d-dev-fix1-*`, `m0d-acc-native` v1) were retained rather
than deleted, per the immutability rule in the evaluation framework. This review
added no new benchmark runs — only read-only verification.

## 5. Gate statement

Closeout review complete: RTM delivered (`docs/requirement-traceability-matrix.md`),
B1–B5 dispositioned, evidence preserved, all work committed as separate
conventional commits on `Sumeet-basfore/feat/m0-foundation`.

**Stopped at the founder review gate.** Pending founder decisions:
1. B1 — provide a premium interface or accept cost-unmeasured M0 closeout.
2. B3 — accept validity annotations (recommended) or authorize one clean
   acceptance re-run.
3. B5 — confirm the M0-B…M0-E interpretation.
4. TAV-16 — overall M0 approval, which alone unlocks M1.
