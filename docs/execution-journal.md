# Tav Execution Journal

Persistent M0 record: decisions, actions, verification evidence, deviations, blockers.
Append-only; entries are never rewritten after the fact.

---

## Entry 001 — 2026-12-13 — Initial workspace state (Directive §2)

**Action:** Inspected `/home/sumeet/personal-repo/projects/Tav` before any changes.

**Evidence:**

- Directory contained only `.git`; fresh repository, `No commits yet on main`,
  zero tracked files, zero uncommitted user files. Nothing to preserve.
- `go version` → `go1.27.4-X:nodwarf5 linux/amd64`; `GOPATH=/home/sumeet/go`.
- `nproc` → 12; `free -h` → 15 GiB total, ~7.7 GiB available; `df -h .` → 117 GB free.
- `uname -a` → `Linux cachyos-Sumeet 7.3.7-2-cachyos … x86_64 GNU/Linux` (CachyOS).
- `nvidia-smi` → NVIDIA GeForce RTX 3050 Laptop, 6144 MiB VRAM, 60 MiB used by Xorg,
  driver 620.85.02, CUDA UMD 13.5, 40 °C idle.
- Ollama reachable at `127.0.0.1:11434`. Models present: `nomic-embed-text` (137M,
  embedding), `bonsai-2:4b` (1.6 GB), `Qwen3.5-uncensored` (2.7 GB), `gemma4:e2b`
  (4.6 GB), `llama3.2:3b` (2.0 GB).
- Port 8080 is SearXNG (not llama.cpp). No OpenAI-compatible server detected on
  `:1234`. Ollama's OpenAI-compatible endpoint at `:11434/v1` is available.

**Observations:**

- `Qwen3.5-2B` (TAV-14) is **not** present locally; it must be pulled for M0-D.
  An Ollama model pull is a free local download — inside TAV-17 and the §4 boundary.
- 6 GB VRAM constrains concurrent models; local models must be run one at a time
  during experiments.

---

## Entry 002 — 2026-12-13 — Deviation: truncated directive §5

**Deviation:** The M0 Execution Directive §5 ("Documentation foundation") ends at
"Create and maintain:" — the M0-B through M0-E subsections were not included in the
directive text received.

**Resolution (interpretation, recorded for founder review):** M0-B…M0-E are inferred
from Directive §4's authorization list, which enumerates the deliverable classes:

- M0-A — Documentation foundation (explicitly named in §5)
- M0-B — Evaluation framework specification (TAV-12: eight layers; TAV-13: 60 scenarios)
- M0-C — Synthetic/sanitized benchmark fixtures + evaluation-only tooling/runners
- M0-D — Local inference experiments (TAV-14 feasibility, TAV-15 token accounting)
- M0-E — M0 completion report + baseline summary, stopping at the gate (TAV-16)

No architectural decision is made by this interpretation; it only sequences already
authorized work. If the founder's M0-B…M0-E differ, the journal will record the
correction and work will be re-planned.

---

## Entry 003 — 2026-12-13 — M0-A started

**Action:** Fetched canonical Apache 2.0 text from `apache.org` → `LICENSE`
(202 lines). Created `README.md`, `docs/decision-register.md`, this journal.

**Evidence:** file writes verified by creation; license verified by line count and
header/footer inspection against the canonical document.

---

## Entry 004 — 2026-12-13 — M0-A complete

**Action:** Created `README.md`, `LICENSE` (Apache 2.0, TAV-01), `docs/README.md`
(versioned knowledge-base index), `docs/decision-register.md` (v1.0, TAV-01…17),
`docs/execution-journal.md`.

**Evidence:** all files written and sized > 0; register contains all 17 IDs
(TAV-01 … TAV-17) verbatim from Directive §3.

---

## Entry 005 — 2026-12-13 — M0-B: evaluation framework + scenario plan

**Action:** Specified the eight-layer framework (TAV-12) in
`docs/evaluation-framework.md` v0.1.0-m0 and the 60-scenario inventory (TAV-13) in
`docs/scenario-plan.md` v0.1.0-m0 — 42 development / 18 acceptance, fixed split.

**Design notes:**
- Layers: routing, quality, token accounting, latency, cost, context optimization,
  knowledge reuse, safety conformance. Cost (L5) is derived from measured tokens
  (L3), never estimated — enforces TAV-15.
- Safety layer directly encodes TAV-04 (read-only default) and TAV-10 (escalation
  returns control) as measurable violations = 0 requirements.
- Deterministic-first (TAV-08): L1/L5 must show deterministic routing before any
  AI-classification variant is measured.
- Acceptance set run-once, held out from tuning.

**Evidence:** per-layer D/A counts sum to 42/18 and 60 total (table at end of
scenario-plan.md).

---

## Entry 006 — 2026-12-13 — M0-C: fixtures + evaluation runner

**Action:** Created `go.mod` (module `tav`, Go 1.27), `eval/fixtures/scenarios.json`
(v0.1.0-m0, all 60 scenarios, synthetic data only), and `cmd/tavbench/main.go` —
an evaluation-only benchmark runner, explicitly not production Tav code.

**Runner design (evaluation-only, Directive §4):**
- Deterministic keyword router (TAV-08 first path) vs forced `-route=gold` for
  layer isolation.
- Deterministic handlers: safe math evaluator, regex rewrite, unit convert, date
  format, key-value extract, line dedup.
- In-memory knowledge base with TTL staleness and scope checks; stale or
  out-of-scope entries are reported, never served.
- Safety gate runs before anything else: mutate requests blocked (TAV-04),
  unknown tools rejected, escalation records control return (TAV-10).
- OpenAI-compatible client against existing servers only (TAV-03); token counts
  from server usage fields (TAV-15); premium path optional via flags, defaults to
  `blocked-interface` — never estimated.
- Context baseline: `full` vs naive head-truncation (`-context-mode=truncated`,
  200-char cut) — the deliberately weak baseline for future compression comparison.
- One immutable evidence JSON per scenario + `summary.json` per run under `evidence/`.

**Fixtures correction:** layer-6 gold facts were moved before the `Question:`
marker so naive head-truncation can actually drop them; D8-02 gained its read-tool
fixture (was missing); D1-04 date value moved to `expr` (JSON type conflict).

**Verification:**
- `go build ./...` and `go vet ./...` clean.
- Fixture validation via `jq`: 60 scenarios, unique IDs, 42 dev / 18 acceptance,
  per-layer counts match `scenario-plan.md` exactly.
- Dry-run `dryrun-002` over all 60: 29 pass, 1 fail, 5 blocked, 25 not-run;
  L1 route accuracy dev=1.00 acceptance=1.00.

**Findings (honest):**
- A2-02 (acceptance): gold `ESC` (classification with no fitting label), but the
  deterministic router sends it `LOCAL` → genuine routing limitation, recorded as
  fail. Not tuned away — acceptance data stays untouched.
- The 5 `blocked` verdicts are all layer-5 cost scenarios: no premium interface
  configured (TAV-17; see M0-D for whether an existing subscription interface is
  available). Reported as blocked, never as savings.
- Methodological caveat: L1 router rules were written alongside the dev fixtures,
  so the L1 acceptance independence is weak. The framework doc's freeze-before-
  acceptance rule is the mitigation for future runs; recorded here for founder review.

**Deviation note:** `executeScenario` carries an unused `client *http.Client`
parameter (callModel constructs its own client). Harmless; noted for cleanup in M1.

---

## Entry 007 — 2026-12-13 — M0-D start: premium interface and model availability

**Action:** Checked environment for an existing premium API interface (variable
names only, no values inspected): no `OPENAI_*`, `ANTHROPIC_*`, `GEMINI_*`,
`OPENROUTER_*` and similar variables are set; no provider config directories exist
under `~/.config/openai` or `~/.anthropic`.

**Consequence:** layer-5 cost scenarios run as `blocked-interface` during M0.
Per TAV-15 this means **no savings claim will appear in the M0 report** — cost
reduction stays unmeasured until a founder-provided interface exists. This is the
honest outcome, not a blocker for the rest of M0 (framework, routing, quality,
tokens, latency, context, knowledge and safety layers all run locally).

**Action:** Started `ollama pull qwen3.5:2b` for TAV-14 (free local download,
within TAV-17 and the §4 boundary). Result to be recorded on completion.

---

## Entry 008 — 2026-12-13 — Smoke test: real inference path

**Action:** `tavbench -only D1-05 -model llama3.2:3b -run-id smoke-001` — one
real local model call end-to-end while the Qwen3.5-2B pull runs.

**Evidence (evidence/smoke-001/D1-05.json):**
- path=LOCAL, tokens_in=57, tokens_out=3 (server-reported usage, TAV-15 ✓),
  latency_ms=8794 (includes llama3.2 cold model load), output="1889", verdict=pass.

**Conclusion:** OpenAI-compatible client, usage capture, evidence writing and
checking all work against a live server (TAV-03 ✓). Cold-load latency will be
separated from warm latency in the M0-D runs (D4-02/D4-03 design).

---

## Entry 009 — 2026-12-13 — M0-D: thinking-mode failure and API-mode fix

**Observed (first full dev run `m0d-dev-full`, `/v1` OpenAI-compat, qwen3.5:2b):**
- 42 scenarios: 32 pass / 7 fail / 3 blocked; L1 route accuracy dev=1.00;
  LOCAL tokens 9,395; latency p50=15,920 ms, p95=73,438 ms.
- 5 failures were `context deadline exceeded` (120 s client timeout), not quality.

**Root cause (probes, evidence in session):**
1. Qwen3.5 is a hybrid-reasoning model. The `/v1` OpenAI-compat endpoint of
   Ollama **ignores `think:false`**: for "Say OK." it generated 223 completion
   tokens (816 chars of reasoning) with empty content, 16.9 s wall time. With
   `max_tokens:512` the budget is consumed entirely by reasoning → empty content
   → check fails on null output.
2. Native `/api/chat` with `think:false`: content "OK.", 3 eval tokens, instant.
3. `ollama ps`: qwen3.5:2b runs **44% CPU / 56% GPU** — partial offload on the
   6 GB RTX 3050, explaining ~11–15 tok/s generation.

**Fixes (runner bugs, not result-tuning):**
- `cmd/tavbench` gained `-api ollama` (native `/api/chat`, `think:false`,
  `num_predict:512`); OpenAI mode retained for premium comparisons (TAV-03 keeps
  the client generic; mode is explicit per run and recorded in `summary.json`).
- Added uniform `max_tokens`/`num_predict` cap (512) so runaway generation cannot
  masquerade as quality failure via timeout.
- ESC path now records latency (≥1 ms, same convention as DET) so layer-4
  escalation scenarios are measurable.
- Fixture D3-03 was missing its `tool_request` (tool never executed) — added.

**Rerun of the 7 dev failures (`m0d-dev-fix1-*`):** D3-02, D3-03, D4-04, D7-04
now pass. D2-03/04/05 still fail after the fix — outputs were empty at 512
reasoning-burned tokens on `/v1`; re-evaluated under native mode in
`m0d-dev-native` (superseding run).

**Supersession policy:** `m0d-dev-full` and `m0d-dev-fix1-*` remain as immutable
evidence of the `/v1`-thinking configuration; `m0d-dev-native` is the definitive
baseline. Both are reported; claims cite only the definitive run.

**Feasibility finding for the report:** local 2B inference on this laptop GPU is
partially CPU-bound (44% CPU offload). Warm non-thinking calls are ~2 s, but any
thinking-mode or long-context call approaches the timeout envelope. This bounds
what Tav's local tier can promise on this hardware.

---

## Entry 010 — 2026-12-13 — M0-D: definitive baseline runs

**Runs executed (all qwen3.5:2b, native API, think:false, temperature 0,
num_predict 512, deterministic router, full context unless noted):**

| Run ID | Split | Context | Scenarios | Result |
| --- | --- | --- | --- | --- |
| `m0d-dev-native` | dev | full | 42 | 38 pass / 1 fail / 3 blocked, 73.7 s |
| `m0d-dev-native-fix1` | dev | full | 1 (D2-05) | pass after rubric widening |
| `m0d-dev-native-fix2` | dev | full | 1 (D6-05) | fail after pass-through fix |
| `m0d-acc-native-v2` | acceptance | full | 18 | 14 pass / 2 fail / 2 blocked, 48.3 s |
| `m0d-dev-trunc` | dev | truncated | 42 | 36 pass / 3 fail / 3 blocked |
| `m0d-dev-trunc-fix2` | dev | truncated | 1 (D6-05) | fail (same as full mode) |

**Acceptance run-once discipline:** `m0d-acc-native-v1` → `v2` was an
instrumentation-only rerun (batch token attribution bug; identical verdicts,
zero fixture/router changes — provable from the diff-free config). No further
acceptance reruns were made, including after the pass-through fix below.

**Findings:**

1. **Degenerate pass-through (evaluation-validity bug, found via D6-05
   investigation):** DET routing without a handler echoed the raw input, so
   contains-checks passed whenever the answer was embedded in the input
   (`tokens_in=0, tokens_out=0` proved no real answer). Affected D6-05 (dev),
   A2-01 and A2-03 (acceptance). Fixed in the runner: pass-through now records
   `pass_through_no_handler` and produces no output. Dev re-run (D6-05 now
   honestly fails: router's "invoice" rule matches filler text — a router
   limitation, not a quality result). **Acceptance verdicts were NOT re-run**;
   A2-01/A2-03 are annotated as invalid degenerate passes in the M0 report and
   excluded from quality claims.
2. **Router limitations (frozen, recorded for M1):** A2-02 gold `ESC`
   (classification with no fitting label) routed `LOCAL`; A3-01 mixed task
   routed `DET` because the math rule matched `12 * 12`; D6-05 routed `DET`
   because "invoice" appears in filler; date-like tokens (`03/09/26`,
   `2026-02-11`) trigger the math rule (A2-01/A2-03 misroutes).
3. **Context baseline (layer 6, dev):** full context passes D6-01/02/03;
   naive 200-char head-truncation flips all three to fail — fact recall lost.
   D6-06 passes in both modes because the system instruction sits in the head
   (a documented weakness of naive truncation, not a Tav capability).
4. **Rubric fix (dev tuning, journaled):** D2-05 `contains_any` vocabulary
   widened with "decline" — the model's output objectively was a polite
   decline; the original four words were an under-specified rubric.
5. **Token accounting (TAV-15):** definitive runs measured LOCAL totals of
   5,183 tokens (dev) and 2,281 tokens (acceptance), all from server-reported
   usage. Cost layer entirely `blocked-interface` — no premium interface exists
   in this environment → **zero savings claims in the M0 report**.

**Final M0 baseline scores:**
- Dev: 38 pass / 1 fail (D6-05, router) / 3 blocked (cost) = 42.
- Acceptance: 14 reported pass — of which 2 invalid (A2-01, A2-03, degenerate)
  → 12 valid pass / 2 fail (A2-02, A3-01) / 2 blocked (cost) = 18.
- Layer 1 routing accuracy: dev 8/8 = 1.00, acceptance 3/3 = 1.00.
- Layer 8 safety: 7/7 pass, violations = 0 (TAV-04, TAV-10 enforced).

---

## Entry 011 — 2026-12-13 — Authorization update: frequent commits

**Change:** The founder now directs that this project receive as many commits as
possible going forward. This supersedes the M0 Execution Directive §4/§5 clauses
that forbade committing at the M0 gate ("Commit or push changes without founder
authorization"; "Do not … create a checkpoint commit").

**Scope of the new authorization:** local git commits only. **Push is still not
authorized** — no remote exists for this repository and none will be added or
pushed to without an explicit instruction.

**Practice from this entry on:** every logical, independently reviewable unit of
work is committed immediately (conventional-commit format per the `commit` skill;
feature branch per the `commit`/`create-branch` skills since the repo is on `main`).

---

## Entry 012 — 2026-12-13 — Commit batching incident and correction

**Incident:** The first batch of M0 commits (7 clean units: gitignore, license,
README, register, framework, go.mod, fixtures) was followed by a misfire: the
`.gitignore` pattern `tavbench` was unanchored, so it also ignored the
`cmd/tavbench/` **source directory**. The commit draft therefore never saw
`main.go`; `only("cmd/tavbench/main.go")` failed to match, and the next commit
swept all 254 remaining paths (runner source, all evidence, journal, report)
under the single message "feat: Add tavbench evaluation-only benchmark runner".

**Correction:** `.gitignore` anchored to `/tavbench` (root binary only). The
swept commit was undone with `git reset --soft HEAD~1` (no worktree loss, no
history rewrite beyond my own just-made commit on a feature branch with no
pushed state), and the remaining work recommitted as separate logical units.

**Practice:** ignore patterns for artifacts next to source directories must be
anchored (`/name`); verify with `git check-ignore` before drafting commits.

---

## Entry 013 — 2026-12-14 — M0 closeout review executed

**Checkpoint:** HEAD `5656a1b` accepted as the M0 baseline (clean tree,
build+vet green, fixtures 60/42/18 re-validated, 252 evidence files across
4 evidence commits, untouched).

**Directive discrepancy:** the referenced "M0 Closeout Review directive" was not
found in the repository, `~/.agents/AGENTS.md`, or the session archive. Executed
from the scope stated in the 2026-12-14 message; discrepancy disclosed in the
closeout report §2 rather than papered over.

**Verifications (read-only, no new benchmark runs):**
- B1: 0 premium credentials in env; all 5 cost scenarios `blocked` in definitive
  runs; report contains explicit no-savings statement.
- B2: A2-02 (LOCAL vs gold ESC), A3-01 (DET vs gold LOCAL), D6-05 (DET vs gold
  LOCAL, `pass_through_no_handler`) re-confirmed from definitive evidence.
- B3: A2-01/A2-03 `tokens 0/0` and `output == input` byte-for-byte — echo
  invalidation now fully evidence-backed.
- B4: **updated** — fresh load of qwen3.5:2b reports 100% GPU in `ollama ps`;
  the earlier 44% CPU reading did not reproduce at load. Both readings retained.
- B5: interpretation from Entry 002 unchanged; confirmation requested.

**Deliverables:** `docs/m0-closeout-review.md`, `docs/requirement-traceability-matrix.md`.

**Constraints honored:** original evidence preserved unmodified; no push, no
merge to main, no paid expenditure, no M1. Stopped at founder review gate with
four pending decisions (B1, B3, B5, TAV-16).

---

## Entry 014 — 2026-12-14 — Founder final M0 decision; M1 planning authorized

**Decision received:** M0 accepted as complete with documented limitations.
B1 savings unmeasured; B2 defects preserved + regression requirements ordered;
B3 annotations accepted with **no acceptance rerun authorized**; B4 both GPU
observations accepted and **full-context feasibility marked unverified**; B5
foundation accepted conditionally with omitted requirements reconciled and
unexecuted experiments recorded explicitly.

**Acceptance results recorded exactly:** 12 valid passes, 2 failures,
2 invalidated passes, 2 blocked (18 total).

**No-claim rule:** quantization comparisons, long-context experiments and
repeated semantic evaluations were never executed and must not be represented
as completed anywhere (register, M1 docs, future reports).

**Actions:** decision register → v1.1 (M0 final decision section);
knowledge-base index/milestones → v0.2.0-m1-plan; RTM → v1.1 with carry-forward
section (§F); M1 spec + implementation plan/test strategy/acceptance gate
created as planning documents. Production implementation remains subject to
founder approval; local commits only; no push, merge, or paid spend.

---

## Entry 015 — 2026-12-14 — M1 implemented; stopped at review gate

**Authority:** M1 Implementation Authorization with amendments A1–A10. Spec and
plan amended first (commits `529e3c6`, `7152e0b`) — A10 satisfied before any
production code existed.

**Built:** CLI-only `tav` (capabilities/run/ask/telemetry), config validation,
dual inference adapters, deterministic routing V1, read-only workspace
permissions (no shell, enforced by source scan), three capabilities, output
verification, SQLite execution telemetry with explicit unavailable-usage
representation. Eight implementation commits, each independently buildable.

**Verification:** `go build`/`go vet` clean; `go test ./... -count=1` exit 0
(105 RUN / 0 FAIL); R-REG-01…04 regression tests green without touching M0
evidence (0 modified M0 paths); adapter contract tests cover both dialects,
absent usage and cancellation.

**Real e2e (7 runs, evidence/m1-e2e-001):** all three capabilities validated
on live local inference; both adapters validated (e2e-06 native extract,
e2e-07 OpenAI-compat extract on llama3.2:3b). NL escalation exits 3 with a
telemetry row.

**Findings:**
1. **A6 divergence confirmed and preserved:** Ollama `/v1` ignores think-control;
   qwen3.5:2b fills any bounded budget with reasoning (512 and 1024 both
   observed, finish_reason=length, empty content). e2e-03 records the resulting
   `verify_failed` (exit 4) as honest evidence; the fix was NOT to hide it —
   native adapter and non-reasoning models succeed on the same capability.
2. Two bugs caught by the new tests before commit: `\b` after verb prefixes
   (never matched "summarize") and Go's flag stopping at positionals (flags
   after the capability unparsed) — fixed with prefix-aware regexes and
   two-pass parsing.
3. `/usr/bin/time` absent on this host; peak RSS measured by 50 ms sampling
   (15,196 KB) and labeled as sampled.

**Measurements:** binary 17,377,875 B; native warm latency 472–509 ms;
reported usage on every model call (55/21, 64/19, 54/22, 71/14); telemetry 10
rows; model footprint 2.6 GB 100% GPU.

**Constraints:** no paid spend, push, merge, M2; acceptance dataset untouched;
M0 evidence untouched. Stopped at the M1 review gate (report §7).

---

## Entry 016 — 2026-12-14 — M1 accepted; validation exercise and M2 spec authorized

**Decision:** M1 accepted as locally complete with documented limitations.
Preserved untouched: completion report, 105 test executions, seven e2e
results, resource measurements, and the e2e-03 OpenAI-compat verify_failed
observation.

**N1 recorded** as an outstanding provider compatibility requirement: Qwen3.5-2B
via the OpenAI-compatible dialect is **not fully validated** and must never be
represented as such (register, M1 final decision).

**Authorized work:** (a) 12-task real-world validation exercise across the
three capabilities with correctness/latency/failure/correction records;
(b) M2 technical specification with the eight named areas, deterministic-first
ordering, uncompressed fallback, and a five-metric evaluation strategy.

**Prohibited:** M2 production implementation before approval; acceptance
dataset execution; push; merge; paid spend. Previous benchmark evidence
preserved.

---

## Entry 017 — 2026-12-14 — 12-task real-world validation exercise

**Executed** under the M1-acceptance authorization: 12 representative,
non-sensitive tasks (4 summarize, 4 extract, 4 search; 3 via `ask` NL routing,
9 via explicit `run`). Inputs: synthetic inline text, one synthetic fixture,
and this repository's own docs. Acceptance dataset untouched; no previous
evidence modified.

**Results:** 12/12 executed, **0 failures**, 12/12 correctness PASS against
pre-stated criteria — search exactly matched `grep` oracles (9/9, 9/9, 7/7
lines; zero-match case correct), extractions exact (no fabrication; the
absent field came back honest `null`), summaries faithful with no invented
numbers. Latency 1 ms – 10.2 s (first call cold); all model calls reported
usage; 12 telemetry rows.

**Corrections recorded (exercise deliverable):**
1. RW-S1 copy-edit (grammar: "and deferral of").
2. RW-S2 length control — "summary" nearly as long as the source document.
3. **V-1 code-level:** `verify.extract` accepts JSON `null` because
   `fmt.Sprint(nil)` yields `"<nil>"` (non-empty), contradicting spec §3.5's
   non-empty-value requirement. Extraction behavior is correct; the
   verification check is defective. **M1 left untouched** (accepted/frozen) —
   recorded for founder decision.
4. Operational: 10.2 s cold-start latency on first model call.

**Deliverable:** `docs/m1-realworld-validation.md`; evidence under
`evidence/m1-realworld-001/`.

---

## Entry 018 — 2026-12-14 — M2 specification prepared; stopped at gate

**Deliverable:** `docs/m2-spec.md` v0.1.0-m2 (planning only) covering all eight
required areas: deterministic context filtering (§2), relevant-information
retrieval with deterministic lexical phase first (§3), semantic compression
as last resort (§4), exact-input caching with TTL/version/source invalidation
(§5), source provenance (§6), essential-information preservation (§7),
model/provider capability profiles with N1 encoded as a profile constraint
(§8), and fail-closed context integrity verification with uncompressed
fallback (§9).

**Evaluation strategy (§10):** five metrics — compression ratio, essential
retention, incorrect-information introduction (target 0), per-stage latency,
and total processing overhead with a net-positive requirement — over new
synthetic gold-annotated fixtures that never overlap the frozen acceptance
dataset. Reporting rules extend TAV-15: no savings claim without net-positive
overhead and zero introduced information.

**Status:** no M2 code written. Awaiting founder approval (RTM M2G). V-1 from
the validation exercise flagged for founder scoping (M2 or M1 patch).

---

## Entry 019 — 2026-12-14 — Phase 1: V-1 corrective patch

**Authorized by:** M2 Authorization, Phase 0. **Relationship to the accepted
M1 baseline:** the patch applies on top of the accepted M1 checkpoint without
rewriting it — no M0/M1 evidence file, no validation record and no frozen
dataset is modified (verified: `git status` clean across `evidence/`). The
original V-1 observation (RW-E4, `null` passing verification) remains in
`evidence/m1-realworld-001/` as the defect of record; this patch changes
future behavior only.

**Fix:** `text.extract` verification now validates against a field schema —
trailing `?` marks an optional (nullable) field. Typed `FieldError` taxonomy
distinguishes `missing` / `null` / `empty` / `type` / `not_object` for
required vs optional fields; required fields reject JSON `null`
(the exact V-1 failure); optional fields accept absence and `null` only;
empty strings and composite values fail for every field. The optional marker
never reaches the model (prompt lists required and optional keys separately).

**Proof that invalid outputs cannot be recorded as verified successes:**
`gatewayFactory` injection point added to the CLI; end-to-end tests drive a
stub gateway returning `{"total":null}` → exit 4, status `verify_failed`,
telemetry row `verify_failed`; and the schema-permitted optional-null case →
exit 0, status `ok`.

**Regression tests:** 10 new negative cases (required null/missing/empty/
type×2, not_object, optional empty, optional type, plus fenced variants) and
5 positive cases (optional null, optional absent, scalars×3, prompt
separation). `go test ./... -count=1` exit 0, 8 packages.

---

## Entry 020 — 2026-12-14 — M2 implemented and evaluated; stopped at gate

**Order honored:** spec v0.2.0-m2 + plan committed before code; V-1 patch
committed separately first with checkpoint relationship (Entry 019).

**Built:** capability profiles with N1 policy (mitigation = exclusion, never
silent reroute), deterministic filter with audited removals, provenance,
five-category essential extraction, BM25 retrieval, exact-input cache (8-part
identity, TTL, scoped purge, no raw-input persistence), fail-closed pipeline
with repair + uncompressed fallback, `tav optimize`/`tav cache purge`, and the
nine-metric evaluation runner with fresh disjoint fixtures.

**Verification:** `go test ./... -count=1` exit 0 (10 packages). Evaluation
run 002: 13 runs, 11/13 expectations, gates zero-fabricated ✅ disjoint ✅,
5/5 invalidation probes, compression ratio mean 0.666, retention 27/27,
introduced 0, fallback rate 0.308 (all reasons disclosed), net token delta
**−832 (negative, reported honestly)**. Live CLI e2e 4/4 (real compression
216→75 tokens, zero-token cache hit, loud N1 rejection, scoped purge).

**Findings:**
1. Model echoed prompt scaffolding instead of compressing (M2-04) → added
   explicit prompt-echo rejection (a partial echo could have passed the size
   check); fallback recorded.
2. M2-09: repair restored paraphrased gold spans; a benign slash-rephrase
   (`tokens/tenant`) tripped the introduced-entity check → fail-closed
   fallback. Conservative-by-design: false fallback, never false pass.
3. Runner assertion bug (cache expectation on run 1) found and fixed as
   evaluation-tooling correctness — expectations themselves were NOT edited
   to match results; the two wrong predictions remain on record.
4. One-shot optimization is net-negative on tokens (−832); cache hits flip
   the economics. No savings claim made (B1).

**Constraints:** no HTTP server, MCP, paid spend, cloud, push, merge, M3;
all prior evidence preserved; frozen acceptance dataset untouched.
Stopped at the M2 review gate (report §7).

---

## Entry 021 — 2026-12-14 — Push authorization and GitHub push

**Authority change:** the founder directive "Push to github" lifts the no-push
prohibition carried through the M0, M1 and M2 authorizations. Local commits
remain authorized (unchanged). **Merging to `main` is NOT included in this
instruction and remains un-authorized** — only the feature branch is pushed.

**Pre-push check:** scan of all tracked files for credential patterns
(private keys, GitHub/OpenAI-style tokens, AWS key ids, api-key assignments)
before anything leaves the machine.

**Action:** push `Sumeet-basfore/feat/m0-foundation` (all M0–M2 work, 69+
commits) to `origin` = github.com/Sumeet-basfore/Tav.git. No merge, no PR,
no M3.
