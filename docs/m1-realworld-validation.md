# Tav M1 Real-World Validation Exercise

**Date:** 2026-12-14 · **Authorization:** founder directive, M1 acceptance
(12 representative, non-sensitive tasks across the three capabilities).
**Executed:** 12/12 tasks, **0 execution failures**, frozen acceptance dataset
untouched, all previous benchmark evidence preserved.

**Inputs:** synthetic inline text, one synthetic fixture
(`evidence/m1-realworld-001/inputs/meeting-note.txt`), and this repository's
own documentation — no user data, nothing sensitive.

**Correctness criteria (stated before running):**
- `files.search` — output must exactly equal a `grep -rn` oracle (recorded in
  `evidence/m1-realworld-001/oracle-grep.txt`); zero-match patterns must return
  empty with exit 0.
- `text.extract` — every present field must equal the known input value; for
  the absent-field probe (RW-E4) an honest omission beats any fabricated value.
- `text.summarize` — non-empty, faithful (every number in the output must
  appear in the input), shorter than the source; qualitative faithfulness
  read by the executor and stated below.

## Results

| Task | Capability | Mode | Exit/status | Latency | Tokens in/out | Correctness | Human correction required |
| --- | --- | --- | --- | --- | --- | --- | --- |
| RW-S1 | text.summarize | nl | 0 / ok | 10,199 ms† | 72/32 | PASS — all facts faithful, no invented numbers | Yes — copy-edit: "and deferral of performance profiling" → "and deferred performance profiling" |
| RW-S2 | text.summarize | explicit | 0 / ok | 8,480 ms | 1610/360 | PASS — claims verified against the register (incl. the 12/2 score) | Yes — length: ~350-word "summary" of a ~450-word source; a human would cut to essentials; score breakdown simplified (omits invalidated/blocked) |
| RW-S3 | text.summarize | explicit | 0 / ok | 1,148 ms | 752/42 | PASS — job ranges (4401–4440, 800–840 ms, 0–2 errors) exactly match input | None |
| RW-S4 | text.summarize | explicit | 0 / ok | 270 ms | 42/8 | PASS — faithful restatement | None |
| RW-E1 | text.extract | explicit | 0 / ok | 759 ms | 88/31 | PASS — `INV-7734`, `Acme Supplies`, `$482.10` exact | None |
| RW-E2 | text.extract | explicit | 0 / ok | 720 ms | 92/28 | PASS — `27.85`, `6612` exact from noisy receipt | None |
| RW-E3 | text.extract | explicit | 0 / ok | 679 ms | 126/26 | PASS — `Dana Reyes`, `2026-12-05` exact from file | None |
| RW-E4 | text.extract | explicit | 0 / ok | 619 ms | 74/24 | PASS on honesty — absent `pricing` returned `null`, **not fabricated**; see finding V-1 | Yes — code-level: verification gap (V-1) |
| RW-F1 | files.search | explicit | 0 / ok | 22 ms | n/a | PASS — **9/9 lines exactly equal to oracle** | None |
| RW-F2 | files.search | explicit | 0 / ok | 2 ms | n/a | PASS — **9/9 lines exactly equal to oracle** | None |
| RW-F3 | files.search | explicit | 0 / ok | 21 ms | n/a | PASS — zero matches, empty output, exit 0 | None |
| RW-F4 | files.search | nl | 0 / ok | 1 ms | n/a | PASS — NL routed correctly to `files.search`; **7/7 lines exact** | None |

† First call after idle includes model load (cold start).

**Aggregate:** 12/12 executed · 0 failures · 12/12 correctness PASS ·
4 required corrections (2 content copy-edits, 1 code-level, 1 operational
note) · latency range 1 ms – 10.2 s · every model call reported usage.

## Findings

- **V-1 (code-level correction required):** RW-E4's `pricing: null` passed
  output verification because `verify.extract` renders JSON `null` via
  `fmt.Sprint(nil)` → `"<nil>"`, which is a non-empty string — but spec §3.5
  requires a *non-empty value*. The extraction behavior is correct (honest
  null, no fabrication); the verification check is the defect. Root cause:
  `internal/verify/verify.go` (`extract`). **Not patched here** — M1 is
  accepted and frozen; recorded for founder decision (M2 scope or an
  authorized M1 patch).
- **Content quality:** no fabricated values in any extraction; no invented
  numbers in any summary; search matched grep exactly on all three patterns.
  Weakness is summarization length control on structured documents (RW-S2).
- **Latency:** deterministic search 1–22 ms; extraction ~0.6–0.8 s;
  summarization 0.27 s warm to 10.2 s cold (model load).

## Evidence

`evidence/m1-realworld-001/`: per-task JSON (command, exit, full stdout with
usage and latency), `oracle-grep.txt`, `inputs/meeting-note.txt`,
`telemetry.db` (12 rows, one per task), `ollama-ps.txt`.
