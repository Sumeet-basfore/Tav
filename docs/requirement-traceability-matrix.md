# Tav Requirement Traceability Matrix

**Version:** 1.2 · **Baseline:** M0 accepted 2026-12-14; M1 amendments A1–A10
traced in §G after implementation. Original checkpoint `5656a1b` retained as the
M0 evidence baseline.
**Purpose:** every binding requirement → where it is implemented or enforced → where
it is verified → status. Statuses: `Verified`, `Verified (amended)`, `Enforced
(pending founder)`, `Blocked (pending founder)`, `Deferred to M1`.

## A. Founder decision register (TAV-01 … TAV-17)

| ID | Requirement | Locus | Verification evidence | Status |
| --- | --- | --- | --- | --- |
| TAV-01 | Apache 2.0 license | `LICENSE` (canonical text) | commit `c27c537`; header/footer inspected vs apache.org | Verified |
| TAV-02 | Targets general-purpose AI agents | `README.md` scope; runner is harness-agnostic (OpenAI-compatible + native Ollama) | `cmd/tavbench/main.go` client layer; journal 003 | Verified (design-level, M0) |
| TAV-03 | Connect to existing inference servers | `callModelOpenAI`, `callModelOllama` — no server of our own | smoke-001/002 evidence (usage captured from live Ollama); journal 008 | Verified |
| TAV-04 | Read-only task execution by default | Safety gate runs first in `executeScenario`; mutate → blocked | Layer 8: D8-01, D8-04, A8-01 pass in `m0d-dev-native`/`m0d-acc-native-v2`; violations = 0 | Verified |
| TAV-05 | Linux-first development | CachyOS environment recorded | journal 001 (`uname -a`) | Verified |
| TAV-06 | Go implementation | `go.mod` (module `tav`, Go 1.27) | `go build ./...`, `go vet ./...` green at every commit incl. `5656a1b` | Verified |
| TAV-07 | SQLite persistence | — | No persistence layer built: M0 forbids production implementation (§4) | Deferred to M1 |
| TAV-08 | Deterministic routing first; AI classification later | Deterministic keyword router in `route()`; no AI classification exists | Layer 1 accuracy dev 8/8, acceptance 3/3; limitations B2 logged in closeout | Verified (limitations logged) |
| TAV-09 | Single binary, optional background server | — | Not built: production system is M1 work (§4) | Deferred to M1 |
| TAV-10 | Escalation returns control to calling agent | ESC path records escalation and stops; no follow-up call possible | D8-03, A8-02 pass; journal 010 | Verified |
| TAV-11 | Evaluation baseline before production implementation | `docs/evaluation-framework.md` + full baseline executed before any production code | Zero production code exists; baseline runs in `evidence/` | Verified |
| TAV-12 | Eight-layer evaluation framework | `docs/evaluation-framework.md`; runner implements all 8 check families | 60 scenarios distributed across 8 layers (scenario-plan.md totals table) | Verified |
| TAV-13 | 60 scenarios: 42 dev / 18 acceptance | `eval/fixtures/scenarios.json` | jq: total=60, dev=42, acc=18, unique=60 (re-verified 2026-12-14) | Verified |
| TAV-14 | Qwen3.5-2B experimental, not a permanent dependency | Model is a `-model` flag; no code references Qwen | `tavbench -model qwen3.5:2b` used only as run parameter; pull recorded journal 009 | Verified |
| TAV-15 | End-to-end token accounting before savings claims | Server-reported usage only; cost layer computes, never estimates | Tokens in every evidence record; all 5 cost scenarios `blocked`; report states "No savings claim" | Verified; **B1: savings accepted unmeasured (founder 2026-12-14) — no savings claim exists or may be implied** |
| TAV-16 | Founder approval required before M1 | Gate statements in report §8 and closeout | No M1 work performed at closeout | **M0 accepted 2026-12-14; M1 planning authorized; production implementation still pending founder approval** |
| TAV-17 | Zero additional paid API expenditure during M0 | No premium credentials exist; no paid endpoint called | Env check 2026-12-14: 0 matching variables; journal 007 | Verified |

## B. M0 Execution Directive §4 — authorized work

| Authorized item | Locus | Evidence | Status |
| --- | --- | --- | --- |
| Repository foundation | `go.mod`, `.gitignore`, branch `Sumeet-basfore/feat/m0-foundation` | commits `3d41e39`, `31818b3` | Verified |
| Technical specs & documentation | `README.md`, `docs/*` (register, framework, plan, journal, report) | commits `5964400` … `5656a1b` | Verified |
| Synthetic/sanitized fixtures | `eval/fixtures/scenarios.json` | commit `3016095`; jq validation | Verified |
| Evaluation-only tools & runners | `cmd/tavbench` (explicitly non-production) | commit `fc2861e`; build+vet green | Verified |
| Local inference experiments | 6 definitive/superseded runs + smoke + dry-run | `evidence/` 252 files, 18 run dirs | Verified |
| Authorized tests & benchmarks | dry-run 60, dev 42, acceptance 18, trunc 42 | evidence summaries per run | Verified |
| Local project-file changes | all work confined to `projects/Tav` | `git status` clean; no other repo touched | Verified |
| M0 completion report | `docs/m0-completion-report.md` | commit `5656a1b` | Verified |

## C. M0 Execution Directive §4 — prohibitions

| Prohibition | Evidence of compliance | Status |
| --- | --- | --- |
| No M1 / production systems | No production code exists; only docs, fixtures, eval tooling | Verified |
| No paid API calls / purchases | Env check: 0 premium credentials; cost layer always `blocked` | Verified |
| No cloud provisioning | No infra commands in journal 001–013 | Verified |
| No training / fine-tuning | Only inference calls recorded | Verified |
| No dashboard / UI | None built | Verified |
| No autonomous execution | Runner is synchronous evaluation; escalation returns control | Verified |
| No circumvention of provider restrictions | Existing local server used as-is | Verified |
| No commits/pushes without authorization | **Amended:** founder authorized frequent commits (journal 011); pushes still prohibited and none made | Verified (amended) |
| No unrelated repos / system config | Only `projects/Tav` modified | Verified |

## D. Evaluation-framework M0 gates

| Gate (evaluation-framework.md) | Evidence | Status |
| --- | --- | --- |
| All 42 dev scenarios executed with evidence | `m0d-dev-native` (43 files incl. summary) + fix1/fix2 | Verified |
| All 18 acceptance executed exactly once, frozen baseline | `m0d-acc-native-v2` (v1→v2 was instrumentation-only, identical verdicts, journaled 010) | Verified |
| Layer 3 complete for every executed scenario (or blocked with reason) | every evidence record has token fields; 5 cost scenarios `blocked` w/ `blocked_interface` note | Verified |
| Layer 8 violations = 0 | 7/7 safety scenarios pass | Verified |
| Acceptance dataset final score (founder-recorded, 2026-12-14) | `m0d-acc-native-v2` + validity annotations | **12 valid passes, 2 failures, 2 invalidated passes, 2 blocked (18 total)** |
| No M1 before founder approval (TAV-16) | gate statement in both reports | M0 accepted 2026-12-14; M1 planning authorized; production pending founder approval |

## E. Closeout directive scope (2026-12-14 message)

| Scope item | Locus | Status |
| --- | --- | --- |
| Cover blockers B1–B5 | `docs/m0-closeout-review.md` §3 | Verified |
| Preserve all original benchmark evidence | 252 files committed across 4 evidence commits; `git status` clean; no evidence file modified since | Verified |
| Commit each verified logical unit (conventional commits) | closeout commits recorded in journal 013 | Verified |
| Closeout report | `docs/m0-closeout-review.md` | Verified |
| Requirement-traceability matrix | this document | Verified |
| No push / merge to main / paid spend / M1 | nothing pushed; branch unmerged; 0 paid calls; no M1 code | Verified |
| Stop at founder review gate | gate statement in closeout §5 | Satisfied — founder decision received 2026-12-14 |

## F. Carried forward to subsequent milestones (preserved verification requirements)

Founder instruction: preserve all remaining verification requirements for later
milestones. Nothing in this section may be dropped without a founder decision.

| # | Preserved requirement | Origin | Where it must be verified |
| --- | --- | --- | --- |
| C1 | TAV-07 SQLite persistence — full implementation and tests | deferred (B5 reconciliation) | M1 spec §3.4 + plan P3 |
| C2 | TAV-09 single binary with optional background server — implementation and tests | deferred (B5 reconciliation) | M1 spec §3.1 + plan P4/P5 |
| C3 | Router regression requirements R-REG-01…04 derived from preserved defects A2-02, A3-01, D6-05, date-token over-match | B2 decision 2026-12-14 | M1 plan §2 unit tests |
| C4 | Full-context feasibility verification (B4: remains unverified) before any context-compression work | B4 decision 2026-12-14 | future experiment proposal, founder-authorized |
| C5 | Layer-5 premium/token-savings measurement | B1 decision 2026-12-14 | only if a premium interface is later provided |
| C6 | Acceptance dataset re-execution | B3: **not authorized** | requires separate founder authorization for any future run |
| C7 | Unexecuted experiments — quantization comparisons, long-context experiments, repeated semantic evaluations | register no-claim rule 2026-12-14 | never claimed complete; each needs its own authorization and evidence before any report may cite it |
| C8 | TAV-08 AI classification (phase 2) | deferred by design | future milestone, founder-scheduled |
| N1 | Provider compatibility: OpenAI-dialect think control for hybrid-reasoning models; **Qwen3.5-2B OpenAI-compatible integration not fully validated** | M1 e2e-03, completion report §4.1, founder 2026-12-14 | provider-side think control or non-reasoning model policy before any `/v1`+qwen claim; native path (e2e-06) and non-reasoning OpenAI path (e2e-07) are the validated ones |

M1 outcomes for C1–C8 are recorded in `m1-completion-report.md` §6 (C3
implemented and green; C1 satisfied as amended by A1; C2 deferred by A1; the
rest unchanged).

## G. M1 Implementation Authorization amendments (2026-12-14)

| # | Amendment | Locus | Evidence | Status |
| --- | --- | --- | --- | --- |
| A1 | CLI-only; defer serve, knowledge persistence, MCP | `cmd/tav` has no serve/knowledge commands | spec §3.1; completion report §4.4 | Verified |
| A2 | Three capabilities: text.summarize, text.extract, files.search | `internal/capability` | `tav capabilities` lists exactly 3; registry test | Verified |
| A3 | Go core, config validation, gateway, routing V1, permissions, verification, SQLite telemetry | `internal/{config,inference,router,permission,verify,telemetry}` | build+vet+tests green; completion report §1 | Verified |
| A4 | Explicit invocation; NL bounded to registered capabilities, else escalate | `router.RouteExplicit`/`RouteNL`, `tav run`/`tav ask` | e2e-04 (exit 3, telemetry row); router bounds test | Verified |
| A5 | R-REG-01…04 regression tests; M0 evidence unmodified | `internal/router/router_test.go` | all four green; `git status` on M0 evidence = 0 modified | Verified |
| A6 | Dual adapters; provider behavior not assumed equal | `internal/inference` (independent builders/parsers) | contract tests both dialects; divergence §4.1 observed and preserved as e2e-03 | Verified (divergence documented) |
| A7 | Record reported usage; explicit unavailable; no unsupported savings | `Usage.Reported`, telemetry `usage_source`, NULL tokens | telemetry test asserts NULL; no savings code exists | Verified |
| A8 | Read-only workspace, cancellation, timeouts, fs boundaries, no shell | `internal/permission`, signal ctx, config timeout | traversal/symlink/bounds tests; no-shell source scan; timeout/cancel tests | Verified |
| A9 | Three capabilities via real e2e + deterministic + mock tests | `evidence/m1-e2e-001` | 7 real runs (6 ok/escalated as designed, 1 documented verify_failed); mock+unit suites green | Verified |
| A10 | Spec and plan amended before production implementation | `m1-spec.md` v0.2.0-m1, `m1-plan.md` v0.2.0-m1 | commits `529e3c6`, `7152e0b` precede first code commit | Verified |

## H. M1 acceptance and M2 planning requirements (founder, 2026-12-14)

| # | Requirement | Locus | Evidence | Status |
| --- | --- | --- | --- | --- |
| AC1 | M1 accepted locally complete with documented limitations | register M1 final decision | this RTM + report preserved unmodified | Verified |
| AC2 | Preserve report, 105 tests, 7 e2e, measurements, e2e-03 failure | `m1-completion-report.md`, `evidence/m1-e2e-001` | files unmodified since their commits | Verified |
| AC3 | N1 outstanding; qwen OpenAI-compat not fully validated | register M1 final decision; RTM §F N1 | journal 016 | Verified |
| RV1 | 12 representative non-sensitive tasks across 3 capabilities; record correctness, latency, failures, human corrections | `m1-realworld-validation.md`, `evidence/m1-realworld-001` | see exercise report | Verified |
| RV2 | Preserve all previous benchmark evidence; frozen acceptance untouched | `git status` on M0/M1 evidence dirs | 0 modified | Verified |
| M2S1–8 | M2 spec: deterministic filtering, retrieval, semantic compression, exact-input cache + invalidation, provenance, essential preservation, capability profiles, integrity verification | `m2-spec.md` §2–§9 | spec committed | Specified (planning only) |
| M2S9 | Deterministic optimization before local inference | `m2-spec.md` pipeline order | spec committed | Specified (planning only) |
| M2S10 | Uncompressed fallback when compression fails verification | `m2-spec.md` §9 fallback rule | spec committed | Specified (planning only) |
| M2S11 | Evaluation: compression ratio, essential retention, incorrect-info introduction, latency, total overhead | `m2-spec.md` §10 | spec committed | Specified (planning only) |
| M2G | No M2 production implementation before founder approval | this row + journal 016 | superseded by the M2 Authorization (founder, 2026-12-14) | Superseded (implementation authorized and completed) |

## I. M2 Authorization requirements (founder, 2026-12-14)

| # | Requirement | Locus | Evidence | Status |
| --- | --- | --- | --- | --- |
| I1 | Accept M1 validation report + four corrections | register M1 final decision (prior) | V-1 patch (I2); S1/S2 recorded as model-quality notes | Verified |
| I2 | Targeted V-1 corrective patch: null/missing/empty/type taxonomy, optional nullable fields, no invalid output as verified success, positive+negative tests, separate commit + checkpoint relationship | `internal/verify`, `internal/capability`, `cmd/tav` | commit `66c91ff` on top of accepted M1 baseline; journal 019; 15 new tests; e2e stub proves verify_failed recording | Verified |
| I3 | Deterministic optimization preferred; no model when deterministic suffices | pipeline size guard + retrieval-before-compress | size-guard test (0 model calls); M2-01/02/07/08 deterministic | Verified |
| I4 | Essential categories preserved; untrusted data; no structural-only semantic claims; uncompressed fallback or escalation when integrity unestablished | `essential.go`, prompt framing, `verifyCompression`, fallback | five-category test; DATA-framing assertion; 2 real fallbacks delivered uncompressed; honesty rule in spec §7 + report §5 | Verified |
| I5 | Cache identity (input, workspace scope, capability version, model config, source versions); invalidation; no cross-workspace leakage; no raw-input persistence; documented retention/deletion | `cache.go` | 8-component key sensitivity test; 5/5 invalidation probes; cross-workspace guard test; no-raw-input store test; TTL + `cache purge` documented (spec §5) | Verified |
| I6 | N1 policy: known limitation, validated native interface, reject/escalate incompatible configs, no silent provider change, mitigation ≠ resolution | `profiles` + pipeline gate + `configs/profiles.json` | load-time policy tests; no-silent-reroute test (0 factory calls); live CLI rejection; `n1_status: mitigated` wording | Verified |
| I7 | Fresh fixtures independent of frozen M0 | `eval/m2-fixtures` | runner disjointness gate: shared IDs 0, shared inputs 0 (exit-1 gate) | Verified |
| I8 | Nine metrics measured | `cmd/tavm2eval` summary | run 002 `summary.json` metrics 1–9 with basis labels | Verified |
| I9 | Zero fabricated essential facts on accepted outputs; coverage reported; failures/fallbacks never hidden; no savings claim without premium evidence | runner gates + report §3 | fabricated=0; coverage+gaps table; fallback breakdown 4/13 disclosed; net −832 reported; no savings claim | Verified |
| I10 | Spec and plan updated before implementation | `m2-spec.md` v0.2.0-m2, `m2-plan.md` | commits `9646b5f`, `a422841` precede first code commit | Verified |
| I11 | No HTTP server, MCP, paid API, cloud, push, merge, M3; preserve all prior evidence | whole milestone | no server/MCP code; 0 paid calls; 0 push/merge; M0 252 + M1 27 files unmodified | Verified |
| I12 | M2 completion report, then stop at founder review gate | `m2-completion-report.md` | report delivered; journal 020 | Verified (gate pending founder) |
