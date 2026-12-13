# Tav

**Make every token count.**

Tav is a local-first intelligence middleware for general-purpose AI agents. It reduces
premium AI consumption through deterministic software, local inference, context
optimization and reusable knowledge — without compromising output quality.

## What Tav is not

- Not an autonomous coding agent
- Not an inference runtime or model-serving platform
- Not a software factory
- Not an orchestration platform

## Stack (approved)

| Area        | Decision                          |
| ----------- | --------------------------------- |
| Language    | Go (TAV-06)                       |
| License     | Apache 2.0 (TAV-01)               |
| Persistence | SQLite (TAV-07)                   |
| Distribution| Single binary, optional background server (TAV-09) |
| Inference   | Connect to existing inference servers (TAV-03); read-only by default (TAV-04) |
| Routing     | Deterministic first, AI classification later (TAV-08) |
| Platform    | Linux-first (TAV-05)              |

See [`docs/decision-register.md`](docs/decision-register.md) for the full set of 17
founder-approved decisions (TAV-01 … TAV-17).

## Status

**M0 — Foundation, evaluation and feasibility.** In progress. No production system
exists yet. M1 requires founder approval (TAV-16).

- Project knowledge base: [`docs/`](docs/)
- Execution journal: [`docs/execution-journal.md`](docs/execution-journal.md)

## Development environment

CachyOS Linux, NVIDIA RTX 3050 Laptop GPU (6 GB VRAM). Local inference runs against
existing servers only (TAV-03); no paid API expenditure during M0 (TAV-17).
