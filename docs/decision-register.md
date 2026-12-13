# Tav Decision Register

**Version:** 1.0 (M0 baseline)
**Status:** All 17 decisions explicitly approved by the founder. Binding for all M0 work.
**Authority:** M0 Execution Directive, §3.

Any change to a decision below requires founder approval. The engineering agent may
challenge a decision on technical grounds (documented in the execution journal) but
may not silently override it.

| ID      | Decision                                                             | Notes |
| ------- | -------------------------------------------------------------------- | ----- |
| TAV-01  | Apache 2.0 license                                                   | LICENSE file at repo root. |
| TAV-02  | General-purpose AI agents                                            | Tav targets any general-purpose agent, not a specific vendor harness. |
| TAV-03  | Connect to existing inference servers                                | No inference runtime of our own; client of what is already running. |
| TAV-04  | Read-only task execution by default                                  | Any mutating capability must be explicitly opted into later (M1+). |
| TAV-05  | Linux-first development                                              | Other platforms are out of scope for M0. |
| TAV-06  | Go implementation                                                    | Single-language codebase. |
| TAV-07  | SQLite persistence                                                   | Embedded, local, zero-ops. |
| TAV-08  | Deterministic routing first; AI classification later                 | Deterministic path must exist and be evaluated before any model-based routing. |
| TAV-09  | Single binary with optional background server                        | CLI usable standalone; server mode is opt-in. |
| TAV-10  | Escalation returns control to the calling agent                      | Tav never continues autonomously after escalation. |
| TAV-11  | Establish evaluation baseline before production implementation       | M0 produces the baseline; no production code before it. |
| TAV-12  | Eight-layer evaluation framework                                     | Specified in `evaluation-framework.md`. |
| TAV-13  | 60 scenarios: 42 development, 18 acceptance                         | Acceptance scenarios are held out from tuning. |
| TAV-14  | Qwen3.5-2B as primary experimental model, not a permanent dependency | Experimental vehicle only; architecture must not hard-code it. |
| TAV-15  | End-to-end token accounting before savings claims                    | No savings claim without measured token counts on both paths. |
| TAV-16  | Founder approval required before M1                                  | M0 ends at a gate, not a merge. |
| TAV-17  | Zero additional paid API expenditure during M0                       | Existing subscriptions usable for premium comparisons only where the interface and provider permissions allow. |

## Derived constraints (not decisions, but binding in M0)

- No commits or pushes without founder authorization (Directive §4).
- No M1 work, cloud provisioning, training/fine-tuning, dashboards, or autonomous
  execution during M0 (Directive §4).
- Planned or simulated evaluations must never be reported as executed (Directive §5).
