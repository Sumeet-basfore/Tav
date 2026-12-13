# Tav M1 Technical Specification

**Version:** 0.2.0-m1 · **Status:** AUTHORIZED — M1 Implementation Authorization
with scope amendments (founder, 2026-12-14). This revision incorporates all ten
amendments and supersedes v0.1.0-m1 before any production code was written
(amendment 10 satisfied).
**Baseline:** M0 accepted with limitations; `evidence/` (252 files) preserved
byte-for-byte; acceptance dataset untouchable (B3).

---

## 1. Goal

A CLI-only production binary, `tav`, that a calling agent invokes for three
registered capabilities — `text.summarize`, `text.extract`, `files.search` —
with deterministic routing V1, read-only workspace execution, output
verification, dual inference adapters, and SQLite-backed execution telemetry.

## 2. Amendments incorporated (A1–A10)

| # | Amendment | Where implemented |
| --- | --- | --- |
| A1 | CLI-only; defer `tav serve`, persistent knowledge management, MCP | §3.1; no serve subcommand, no knowledge store |
| A2 | Three initial capabilities | §4 |
| A3 | Go core, config validation, inference gateway, routing V1, permissions, output verification, SQLite telemetry | §3 |
| A4 | Explicit invocation; NL routing bounded to registered capabilities, else escalate | §5 |
| A5 | R-REG-01…04 regression tests; M0 evidence unmodified | §6, plan §2 |
| A6 | Ollama-native **and** OpenAI-compatible adapters; behavior not assumed equal | §7 |
| A7 | Record usage where reported; represent unavailable explicitly; no unsupported savings claims | §7, §8 |
| A8 | Read-only workspace, cancellation, timeouts, filesystem boundaries; **no arbitrary shell execution** | §8 |
| A9 | Three capabilities validated by real end-to-end local execution + deterministic + mock-backed tests | plan §2 |
| A10 | Spec and plan amended before production implementation | this document + `m1-plan.md`, committed before code |

## 3. Architecture (Go, stdlib-first; one dependency: pure-Go SQLite driver)

### 3.1 Binary (TAV-09, A1)

```
tav capabilities                      # list registered capabilities
tav run <capability> [flags]          # explicit invocation (A4)
tav ask "<natural language task>"     # bounded NL routing (A4)
tav telemetry [-n N]                  # read back execution telemetry
```

Exit codes: `0` ok · `2` config/usage error · `3` escalated (control returned
to caller, TAV-10) · `4` execution/verification error. **No `serve`.**

### 3.2 Configuration validation (A3)

JSON config file (optional `-config`) with flag overrides: `adapter`, `base_url`,
`model`, `workspace_root`, `telemetry_path`, `timeout_seconds`.
`Validate()` enforces: adapter ∈ {ollama, openai}; absolute http(s) URL;
non-empty model; timeout > 0; workspace root exists, is a directory, is absolute
after resolution; telemetry parent directory exists. Errors are specific and
fail before any execution.

### 3.3 Inference gateway (A3, A6, A7)

Interface `Gateway.Generate(ctx, Request) (Response, error)` with two
independent adapters — separate request builders, separate response parsers,
separate error mapping; provider behavior is never assumed equal:

| | `OllamaAdapter` | `OpenAIAdapter` |
| --- | --- | --- |
| Endpoint | `POST {base}/api/chat` | `POST {base}/chat/completions` |
| Controls | `think:false`, `options.num_predict` | `max_tokens` |
| Usage source | `prompt_eval_count` / `eval_count` | `usage.prompt_tokens` / `completion_tokens` |
| Usage absence | counts missing → `Reported=false` | `usage` absent → `Reported=false` |
| Completion signal | `done` flag | `choices[0].message.content` |

`Usage{Reported bool, TokensIn, TokensOut int}` — `Reported=false` is stored as
explicit `usage_source='unavailable'` with NULL token columns (A7). **No savings
computation exists anywhere in M1** (B1).

### 3.4 Permissions and safety (A8)

- Workspace root resolved absolute; every file path resolved via join → abs →
  `filepath.Rel` containment check; traversal (`../`, absolute paths outside,
  symlink entries) rejected.
- Read-only: all opens are `O_RDONLY`; directory walks skip symlinks.
- **No shell:** no `exec.Command*` anywhere in production code — enforced by a
  source-scanning test.
- Cancellation: SIGINT/SIGTERM → context cancel; every invocation runs under a
  config-derived timeout; timeout and cancellation are distinct telemetry
  statuses.

### 3.5 Output verification (A3)

Post-execution checks before a result is accepted:
- `text.summarize`: non-empty, valid UTF-8, ≤ 16 KiB.
- `text.extract` (corrected by the authorized V-1 patch): output parses (after
  fenced-code stripping) as a JSON object validated against the field schema.
  Field names suffixed `?` are optional (nullable when present). Distinct
  failures: `missing` key, `null` in a required field, `empty` string,
  `type` (composite object/array values), `not_object`. Optional fields may
  be absent or `null`; empty strings and composite values fail for every
  field. Scalars (string/number/bool) are the only accepted value shapes.
  Any failure maps to status `verify_failed` — invalid output can never be
  recorded as a verified success.
- `files.search`: every reported path contained in the workspace; match count
  ≤ 200 cap. Failure → status `verify_failed`, never reported as ok.

### 3.6 SQLite execution telemetry (A3, A7; TAV-07 as amended by A1)

Single table, one row per invocation (including escalations and failures):

```
execution(id, ts, capability, mode explicit|nl, adapter ollama|openai|none,
          model, status ok|escalated|error|timeout|canceled|verify_failed,
          usage_source reported|unavailable|not_applicable,
          tokens_in NULL|int, tokens_out NULL|int, latency_ms, error)
```

Persistent knowledge management is **deferred** (A1) — no knowledge table.

## 4. Capabilities (A2)

| Capability | Input | Execution | Output |
| --- | --- | --- | --- |
| `text.summarize` | `--input <text>` or `--input-file <workspace-relative>` | inference gateway | summary text |
| `text.extract` | same + `--fields a,b,c` | inference gateway, structured-output prompt | JSON object with all fields |
| `files.search` | `--pattern <regex>` `[--path <rel>]` | deterministic Go walk + regexp (no model) | `path:line:text` matches, capped |

All file inputs and outputs honor §3.4 boundaries. `files.search` performs no
inference call → `usage_source='not_applicable'` (distinct from `unavailable`).

## 5. Routing contract (A4)

- **Explicit:** capability name must be in the registry; unknown name → usage
  error (exit 2) listing registered capabilities.
- **Natural language:** ordered deterministic verb rules may return exactly one
  of the three registered capabilities, or **escalate** (exit 3, JSON
  `escalated:true` + reason). Unsupported or mixed tasks escalate; the router
  contains no deterministic-execution shortcut and no numeric/date patterns.

## 6. Regression requirements (A5, from preserved B2 defects)

| ID | Required behavior (tested; M0 evidence untouched) |
| --- | --- |
| R-REG-01 | task with no matching capability verb (e.g. classification) → escalate, never misrouted |
| R-REG-02 | mixed task with unsupported elements (e.g. "compute … then summarize") → escalate, never partially executed |
| R-REG-03 | capability nouns in filler ("invoice") do not route; verb decides ("search for invoice" → `files.search`) |
| R-REG-04 | date/version tokens never influence routing (no math path exists) |

## 7. Explicit non-goals

`tav serve`, persistent knowledge, MCP, AI classification (TAV-08 phase 2),
context compression (B4 — full-context unverified), premium calls or savings
reporting (B1), dashboards, cloud, training, autonomous execution, M2, and any
execution of the acceptance dataset (B3). Unexecuted M0 experiments
(quantization, long-context, repeated semantic evaluation) remain unclaimable
(register no-claim rule).

## 8. Constraints

CachyOS · RTX 3050 6 GB · existing local servers only · Go · zero paid spend ·
conventional local commits only (no push/merge) · evidence for every run ·
acceptance dataset preserved.
