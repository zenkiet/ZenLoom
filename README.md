# ZenLoom

AI-assisted backlog refinement for engineering teams.

ZenLoom turns a written user story into a reviewed, sized, and broken-down set
of engineering tasks inside [Plane](https://plane.so/), with a human kept in
the loop at the only two decisions that matter: *is the breakdown correct?* and
*who picks it up?*

Status: Phase 1 shipped (`breakdown-service`). Phases 2–4 specified in
[`plans/`](./plans).

---

## What it does

```
                  ┌─────────────────┐
   Plane ──webhook┤    Windmill     ├── Slack (approval, daily digest)
                  │  (orchestration)│
                  └────────┬────────┘
                           │ HTTP
                           ▼
                  ┌─────────────────┐         ┌──────────────────┐
                  │ breakdown-svc   │ ──HTTP─►│   clipproxyapi   │
                  │   (Go 1.26)     │         │   (OpenAI-comp.) │
                  └────────┬────────┘         └──────────────────┘
                           │ append
                           ▼
                  data/drafts.jsonl
                  data/approved.jsonl

   Metabase  ──read-only──►  Plane Postgres
```

1. A story is created in Plane with the `intake` label.
2. Windmill calls `/readiness`. If the story is vague, it posts clarification
   questions back to the issue and stops.
3. When the issue moves into a cycle, Windmill calls `/breakdown`.
4. The draft is posted to Slack with Approve / Edit & Approve / Reject buttons.
5. On approval, Windmill creates sub-issues in Plane and POSTs the final
   version to `/feedback`. The pair `{draft, approved}` becomes the dataset
   used to refine prompts.

The `breakdown-service` repository contains the part you own end-to-end.
Everything else (Plane, Windmill, Metabase) is configured, not coded.

---

## Project layout

```
cmd/breakdown/             Entrypoint (main.go)
internal/
  config/                  env loading
  llm/                     clipproxyapi (OpenAI-compatible) client
  prompt/                  system prompts (readiness + breakdown taxonomy)
  breakdown/               domain types + Validate()
  store/                   append-only JSONL writer
  httpapi/                 routes, middleware, structured-LLM helper
docker/
  breakdown/Dockerfile     multi-stage, distroless/static
  plane/                   self-host Plane stack
  windmil/                 self-host Windmill stack
  metabase/                self-host Metabase stack
docker-compose.yml         breakdown-service only
plans/                     Phase-by-phase implementation plan
SPEC.md  PLAN.md  DECISIONS.md
```

Go 1.26, standard library only. Zero third-party dependencies (`go.mod` has
no `require` entries). Stateless HTTP service; the only persistent state is
two append-only JSONL files.

---

## Tutorial: from zero to a running service

This walks through everything you need to send a story in and get a structured
breakdown back. It does **not** set up Plane, Windmill, or Slack — that is
Phase 2 (`plans/05-phase2-orchestration.md`).

### Prerequisites

| Need                                  | Why                                       |
| ------------------------------------- | ----------------------------------------- |
| Go 1.26+                              | build and test locally                    |
| Docker + Docker Compose v2            | container runtime                         |
| `curl` and `jq`                       | smoke testing                             |
| Access to an OpenAI-compatible proxy  | LLM gateway (default: `clipproxyapi`)     |

If your team already runs `clipproxyapi`, you can use it directly. Otherwise,
any OpenAI-compatible endpoint (Ollama, vLLM, LiteLLM, OpenAI itself) will
work — only the `/v1/chat/completions` shape is required.

### Step 1 — Configure environment

Create a `.env` file at the repository root. `docker-compose.yml` reads from it.

```bash
cat > .env <<'EOF'
LLM_BASE_URL=http://10.10.10.115:8317
LLM_API_KEY=replace-me
MODEL_STRONG=claude-sonnet-4-5
MODEL_CHEAP=claude-haiku-4-5
EOF
```

| Variable        | Default                    | Used by                  |
| --------------- | -------------------------- | ------------------------ |
| `PORT`          | `8080`                     | HTTP listen port         |
| `LLM_BASE_URL`  | `http://10.10.10.115:8317` | `internal/llm`           |
| `LLM_API_KEY`   | — (empty allowed)          | `Authorization` header   |
| `MODEL_STRONG`  | `claude-sonnet-4-5`        | `/breakdown`             |
| `MODEL_CHEAP`   | `claude-haiku-4-5`         | `/readiness`             |
| `DATA_DIR`      | `/data` (container)        | JSONL location           |

The `.env` file is in `.gitignore`; never commit credentials.

### Step 2 — Build and test locally

```bash
go test ./...
go build -o /tmp/breakdown ./cmd/breakdown
```

All four packages should pass; the binary lands at `/tmp/breakdown`.

### Step 3 — Run with Docker Compose

The compose file expects an external network called `zenloom-net` (shared
with Plane, Windmill, and Metabase in later phases).

```bash
docker network create zenloom-net    # once per machine
docker compose up -d --build
```

Verify:

```bash
docker compose ps
docker compose logs -f breakdown-service
```

You should see one structured JSON log line like:

```json
{"time":"...","level":"INFO","msg":"listening","addr":":8080"}
```

### Step 4 — Smoke test the endpoints

Health:

```bash
curl -s localhost:8080/health
# {"ok":true}
```

Readiness on a vague story (expected: `ready=false` with clarification questions):

```bash
curl -s localhost:8080/readiness \
  -H 'Content-Type: application/json' \
  -d '{"story":"add a search bar"}' | jq .
```

Readiness on a well-formed story:

```bash
curl -s localhost:8080/readiness -H 'Content-Type: application/json' -d @- <<'JSON' | jq .
{
  "story": "## Add CSV export to the reports page\n\n**Scope:** new \"Export CSV\" button on /reports, downloads the currently filtered table.\n\n**Acceptance criteria:**\n- Button visible only to users with role=analyst.\n- CSV columns match visible table columns.\n- Filename includes ISO date.\n\n**API:** GET /api/reports/export?filter=<json> returns text/csv.\n\n**Figma:** https://figma.example/file/xyz?node=1:23"
}
JSON
```

Breakdown (only call this on a story `/readiness` accepted):

```bash
curl -s localhost:8080/breakdown -H 'Content-Type: application/json' -d @- <<'JSON' | jq .
{
  "story": "<paste the ready story from above here>"
}
JSON
```

The response includes a `draft_id`. The service has now appended one line to
`./data/drafts.jsonl`:

```bash
tail -n 1 data/drafts.jsonl | jq .
```

### Step 5 — Submit the leader-approved version

After a human edits the draft, POST the final version back. The `draft_id`
must match the one returned from `/breakdown`.

```bash
curl -s localhost:8080/feedback -H 'Content-Type: application/json' -d '{
  "draft_id": "<paste draft_id here>",
  "approved": {
    "story_summary": "Add CSV export to reports page",
    "tasks": [
      {
        "title": "ExportButton component",
        "type": "ui-component",
        "complexity": "S",
        "acceptance_criteria": ["visible only to role=analyst"],
        "test_requirements": ["renders for analyst, hidden for others"],
        "dependencies": [],
        "suggested_level": "junior"
      }
    ],
    "risks": []
  }
}' | jq .
# {"ok":true}
```

The pair `(drafts.jsonl line, approved.jsonl line)` is what the prompt
refinement ritual in Phase 3 diffs.

### Step 6 — Inspect logs

```bash
docker compose logs --tail=50 breakdown-service | jq -c .
```

Each request carries an `id` field that you can grep for across logs.

### Step 7 — Stop and clean up

```bash
docker compose down
# data/ persists on host; remove it if you want a clean slate
```

---

## HTTP API

| Method | Path         | Body                            | Response                                                   |
| ------ | ------------ | ------------------------------- | ---------------------------------------------------------- |
| GET    | `/health`    | —                               | `{"ok":true}`                                              |
| POST   | `/readiness` | `{"story":"…"}`                 | `Readiness` (see [SPEC §5.1](./SPEC.md))                   |
| POST   | `/breakdown` | `{"story":"…"}`                 | `{"draft_id":"…", …Breakdown}` ([SPEC §5.2](./SPEC.md))    |
| POST   | `/feedback`  | `{"draft_id":"…","approved":…}` | `{"ok":true}`                                              |

Error responses are `{"error":"<message>"}` with appropriate status:

- `400` invalid body or missing required field
- `502` LLM upstream failure (after one retry)
- `500` panic or unrecoverable internal error

Per-request LLM timeout is 60 seconds. Server graceful shutdown is 65 seconds
so an in-flight LLM call can finish before the process exits.

### Robustness notes

- Output JSON from the LLM is decoded into Go structs and runs through
  `Validate()`. If decode or validation fails, the service retries **once**
  with the validation errors injected back into the prompt. A second failure
  returns `502`.
- ` ```json ` fences are stripped automatically.
- `drafts.jsonl` and `approved.jsonl` are append-only and concurrency-safe
  (`sync.Mutex` + `O_APPEND`). Lines are JSON objects with an RFC3339Nano `ts`
  field added by the server.

---

## Development

```bash
go vet ./...
go test ./...
go build ./cmd/breakdown
```

Pre-commit and pre-push hooks live in `lefthook.yml`. Install with:

```bash
go install github.com/evilmartians/lefthook@latest
lefthook install
```

Hooks:

- `pre-commit`: `go vet ./...`, `go build ./...`
- `pre-push`: `go test ./...`

### Adding a new task type

1. Append the type to `validType` in [`internal/breakdown/validate.go`](./internal/breakdown/validate.go).
2. Append it to the enum list in [`internal/prompt/prompt.go`](./internal/prompt/prompt.go).
3. Add a test case in [`internal/breakdown/validate_test.go`](./internal/breakdown/validate_test.go).
4. Re-run Phase 0 stories against the new prompt to confirm no regression.

### Refining the prompt

Phase 0 (`plans/02-phase0-validate.md`) describes the manual rubric. The short
version: run 5 representative stories through the prompts, score the
breakdowns, tighten the prompt until 4/5 are usable with light edits. The
feedback ritual in Phase 3 turns the diff between `drafts.jsonl` and
`approved.jsonl` into ongoing prompt improvements.

---

## Roadmap

| Phase | Status   | Reference                                            |
| ----- | -------- | ---------------------------------------------------- |
| 0     | manual   | `plans/02-phase0-validate.md`                        |
| 1     | shipped  | this repository (`cmd/breakdown`, `internal/`)       |
| 2     | designed | `plans/05-phase2-orchestration.md` (Windmill, Slack) |
| 3     | designed | `plans/06-phase3-metrics.md` (Metabase, cron)        |
| 4     | designed | `plans/07-phase4-hardening.md` (adoption, backups)   |

Risk register and per-phase exit criteria are in
[`plans/08-risks-and-checklists.md`](./plans/08-risks-and-checklists.md).

---

## Design rules worth knowing

These are non-negotiable; they shape the codebase and the product equally.
Full reasoning in [`DECISIONS.md`](./DECISIONS.md).

- **AI drafts, humans decide** (D1). The service never creates issues
  directly in a sprint.
- **Anti-GIGO readiness gate** (D2). Vague stories return clarification
  questions, not tasks.
- **Decompose just-in-time** (D3). Breakdown happens when an issue enters
  a cycle, not at intake.
- **Flow control, not micro-deadlines** (D5). WIP limits, aging alerts,
  blocker board. The only real deadline is the sprint boundary.
- **Pull model, no auto-assignment** (D6). AI suggests a level; humans pull.
- **Metrics never slice by individual** (D13). No leaderboards, ever.
- **Minimal infrastructure, manual first** (D12). Each stack is one
  compose file; build out only what manual flow proves necessary.

---

## License

See [`LICENSE`](./LICENSE).
