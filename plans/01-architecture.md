# 01 — Architecture

## Boundaries (matches SPEC §3)

```
                ┌──────────────┐
   Plane ──webhook──►          │
                │   Windmill    ── Slack (approval link, digest)
                │  (orchestr.) │
                └─────┬────────┘
                      │ HTTP
                      ▼
              ┌────────────────┐         ┌────────────────┐
              │ breakdown-svc  │ ──HTTP─►│  clipproxyapi  │
              │   (Go, this)   │         │  10.10.10.115  │
              └─────┬──────────┘         └────────────────┘
                    │ append
                    ▼
              data/drafts.jsonl
              data/approved.jsonl

   Metabase ──read-only──► Plane Postgres
```

The Go service is the only thing we own end-to-end. Everything else is
configured. This is intentional (D12).

## No frontend — why

1. Approval UX = Slack message → Windmill resume URL. That is already a UI.
2. Issue/cycle/board UX = Plane. Re-skinning would compete with the source of truth (D7).
3. Metrics = Metabase. We do not want to maintain charts (D8).
4. Service contract = JSON in / JSON out. No session, no auth, no per-user state.
5. Adding FE before Phase 0 passes is the textbook over-engineering anti-pattern
   (D12). If FE is ever needed, scope is one read page on top of `drafts.jsonl` /
   `approved.jsonl`, not a SPA.

If/when leader stops wanting to click through Slack: revisit. Until then, no FE.

## Go layout (kept flat)

```
.
├── cmd/
│   └── breakdown/             # main.go — wires flags/env, starts server
├── internal/
│   ├── config/                # env loading, defaults
│   ├── llm/                   # clipproxyapi client (OpenAI shape)
│   ├── prompt/                # SystemReadiness, SystemBreakdown
│   ├── breakdown/             # domain types (Readiness, Task, Breakdown), validators
│   ├── store/                 # append-only JSONL writer
│   └── httpapi/               # handlers: /readiness /breakdown /feedback /health
├── docker/
│   └── breakdown/Dockerfile   # multi-stage: distroless/static
├── docker-compose.yml         # breakdown-service stack
├── plans/                     # this folder
├── SPEC.md / PLAN.md / DECISIONS.md
└── go.mod
```

Notes (matches `golang-project-layout` skill):

- No `pkg/` — nothing is consumed by external repos yet.
- No `api/` folder — the contract lives in `internal/breakdown` types and `SPEC.md`.
- One `cmd/`. If a CLI tool is ever added, it gets its own folder.
- `internal/httpapi` not `internal/server` — handlers, not generic plumbing.

## Dependencies (zero third-party)

| Need | Choice | Why |
|---|---|---|
| router | `net/http.ServeMux` (Go 1.22+ patterns) | no chi, no gin |
| validation | hand-written `Validate()` on structs | zod replacement; no `go-playground/validator` |
| logging | `log/slog` | structured, stdlib |
| config | `os.Getenv` + tiny helper | no `viper` for 6 env vars |
| HTTP client | `net/http` | no `resty` |
| tests | `testing` + `net/http/httptest` | no `testify`; table tests are fine |

`go.mod` has zero `require` entries. This is the floor; do not regress.

## Runtime model

- Stateless HTTP server. Restartable. JSONL is the only on-disk state.
- One LLM call per request (readiness or breakdown). Synchronous. If you want
  async, push it to Windmill (which is the whole point of having Windmill).
- Retries: exactly 1 retry on JSON validation failure, exactly as the TS demo
  (D10). No exponential backoff because clipproxyapi is local.
- Timeouts: `http.Server.ReadHeaderTimeout=5s`, per-request context with 60s
  cap; LLM client uses the request context — cancellation propagates.

## Error handling shape

- Public errors → JSON `{ "error": "<message>" }` with appropriate status.
- 400 for bad request body / missing fields.
- 502 for LLM/proxy failures (matches TS behavior).
- 500 only for truly unexpected (panic → recover middleware logs + 500).
- Internal errors wrapped with `fmt.Errorf("step: %w", err)`; logged with `slog`
  including request id (carried via `context.Context`).

## What we explicitly do NOT build

- a database (Plane has one; we only append JSONL)
- auth (Windmill calls us inside the docker network)
- a queue (Windmill is the queue)
- a UI (see top)
- multi-tenant anything
