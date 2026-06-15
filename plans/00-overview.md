# ZenLoom — Implementation Plan (Go rewrite)

Status: draft v0.1 · 2026-06-14

> Cross-references: `SPEC.md`, `PLAN.md`, `DECISIONS.md`.
> This folder breaks the high-level `PLAN.md` into actionable phases for a Go
> implementation. One file per concern, kept short on purpose (D12).

## Why Go

- single static binary, no node_modules churn on a self-hosted box
- one process, low memory, fits the "minimal infra" rule (D12)
- stdlib `net/http` (Go 1.22+ `ServeMux` patterns) is enough — no router dep
- typing + linters keep the JSON contract honest (matches D10 zod role)

## Does this project need a frontend?

**No.** Decided. See `01-architecture.md` §"No frontend" for the reasoning.

UI is borrowed from upstream products on purpose:

| Surface                     | Owner                                 |
| --------------------------- | ------------------------------------- |
| Backlog / issues / cycles   | Plane                                 |
| Approval click              | Slack message + Windmill suspend link |
| Dashboards / metrics        | Metabase                              |
| Ops control (cron, retries) | Windmill                              |

A custom FE would duplicate Plane + Slack, slow Phase 0/1, and break D12.
If a "draft review" page is ever wanted later, it can be added without
touching the service.

## Phase map

| File                         | Phase | Output                                             |
| ---------------------------- | ----- | -------------------------------------------------- |
| `01-architecture.md`         | –     | layout, dep choices, no-FE rationale               |
| `02-phase0-validate.md`      | 0     | 5 stories run through prompts by hand              |
| `05-phase2-orchestration.md` | 2     | Windmill flow + Slack approval + Plane API         |
| `06-phase3-metrics.md`       | 3     | Metabase read-only PG + dashboards + cron controls |
| `07-phase4-hardening.md`     | 4     | adoption, backups, prompt refinement ritual        |
| `08-risks-and-checklists.md` | –     | exit criteria + risk register condensed            |

Phase 1 (Go core) is **shipped** — see code under `cmd/breakdown` and `internal/`.

## Senior, not complicated

Constraints I am holding myself to while writing this plan and the code:

- one binary, one `cmd/breakdown`
- `internal/` only; no `pkg/` until something is actually reused
- stdlib first: `net/http`, `encoding/json`, `log/slog`, `context`
- one third-party HTTP helper at most (router); zero ORMs
- no DI framework, no codegen for routes
- comments only where logic is non-obvious; doc comments on exported funcs
- no premature abstraction: interfaces appear when there is a real 2nd impl
