# Tav Knowledge Base

**Version:** 0.5.0-m2-review
**M0 accepted:** 2026-12-14 — founder final decision, with documented
limitations (B1–B5 dispositions in `decision-register.md`).
**M1:** accepted 2026-12-14; V-1 patch applied; N1 still outstanding.
**M2:** implementation + evaluation complete 2026-12-14,
**at the founder review gate** (`m2-completion-report.md`).
**Change policy:** every doc below carries its own version; bump on substantive
change and append an execution-journal entry. Decisions live only in the register.

| Document                          | Version  | Purpose |
| --------------------------------- | -------- | ------- |
| `../README.md`                    | 0.1.0-m0 | Project identity, scope, non-goals |
| `../LICENSE`                      | 2.0      | Apache 2.0 (TAV-01) |
| `decision-register.md`            | 1.1      | TAV-01…17 + M0 final decision (B1–B5, no-claim rule) |
| `evaluation-framework.md`         | 0.1.0-m0 | Eight layers (TAV-12), measurement rules, M0 gates |
| `scenario-plan.md`                | 0.1.0-m0 | 42 development + 18 acceptance scenario inventory |
| `execution-journal.md`            | append   | Decisions, actions, evidence, deviations, blockers |
| `m0-completion-report.md`         | 1.0      | M0 results, blockers B1–B5, evidence index |
| `m0-closeout-review.md`           | 1.0      | Checkpoint acceptance, blocker dispositions, gate |
| `requirement-traceability-matrix.md` | 1.2   | Requirement → locus → evidence → status, + M1 carry-forward + A1–A10 trace |
| `m1-spec.md`                      | 0.2.0-m1 | M1 technical specification (authorized, amendments A1–A10) |
| `m1-plan.md`                      | 0.2.0-m1 | M1 implementation plan, test strategy, acceptance gate (authorized) |
| `m1-completion-report.md`         | 1.0      | M1 gate deliverables: results, test evidence, measurements, limitations, unresolved requirements |
| `m1-realworld-validation.md`      | 1.0      | 12-task real-world exercise: correctness, latency, failures, corrections |
| `m2-spec.md`                      | 0.2.0-m2 | M2 technical specification (approved with amendments) + 9-metric evaluation strategy |
| `m2-plan.md`                      | 0.1.0-m2 | M2 implementation plan, test strategy, gate |
| `m2-completion-report.md`         | 1.0      | M2 gate deliverables: metrics 1–9, evidence, measurements, limitations, unresolved requirements |

## Milestone status

| Milestone | State |
| --------- | ----- |
| M0-A…M0-E | complete (2026-12-13) |
| M0 founder decision | **accepted with limitations, 2026-12-14** (B1 savings unmeasured; B2 defects preserved + regression requirements; B3 annotations accepted, no rerun authorized; B4 GPU observations accepted, full-context unverified; B5 conditional acceptance) |
| M1 planning | authorized and completed 2026-12-14 (spec/plan amended for A1–A10 before code) |
| M1 production implementation | **accepted 2026-12-14 — locally complete with documented limitations (N1 outstanding)** |
| M1 real-world validation | complete 2026-12-14 (12 tasks, `m1-realworld-validation.md`) |
| M2 specification | approved with amendments 2026-12-14 (M2 Authorization) |
| M2 V-1 corrective patch | complete 2026-12-14 (separate commit, checkpoint recorded) |
| M2 production implementation | **complete 2026-12-14 — at the founder review gate, awaiting approval** |
| M2 → next milestone | **closed — founder approval required; M3 prohibited** |
