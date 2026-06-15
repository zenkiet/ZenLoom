# 08 — Risks & checklists

Condensed from `PLAN.md` "Rủi ro & cách giảm" + lessons specific to the Go port.

## Risk register

| # | Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|---|
| R1 | Team doesn't adopt — leader is the only user | High | High | Phase 0 must prove value before infra. Keep ceremonies light. Never use this as a surveillance tool. (D6, D13) |
| R2 | Plane breaking change across `APP_RELEASE` | Medium | High | Pin tag, snapshot env, backup PG before upgrade. Read release notes. |
| R3 | clipproxyapi model name mismatch | Medium | Medium | Phase 1 smoke test catches it. `/readiness` 404 → wrong `MODEL_*`. |
| R4 | LLM returns invalid JSON | Medium | Low | One retry with validation issues injected (D10, mirrors TS). 502 after 2nd. |
| R5 | Metrics get sliced per person | High (cultural) | High | D13 is a hard rule. Reject any panel that groups by `assignee` other than blocker/WIP. |
| R6 | Windmill flow becomes spaghetti | Medium | Medium | Each step is one Windmill script. No script > 100 lines. Use Windmill variables for secrets only, not for logic. |
| R7 | JSONL files grow without bound | Low | Low | Rotate yearly (`mv drafts.jsonl drafts-2026.jsonl`). Both files are append-only, rotation is safe. |
| R8 | Go service becomes "the place where everything goes" | Medium | Medium | Reject features that belong to Windmill. The service is two endpoints + a log. |
| R9 | Approval bottlenecks on leader | Medium | High | Triage rule (D4): well-formed/low-risk draft = quick approve via Slack button; risky ones get edited. Don't review everything word-by-word. |
| R10 | Prompt drift undetected | Low | Medium | Diff ritual every 1–2 weeks (D11). Commit each prompt change with rationale. |

## Phase-by-phase exit checklist

### Phase 0
- [ ] 5 real stories ran through prompts manually
- [ ] ≥ 4/5 stories scored ≥ 2 by leader
- [ ] Vague stories correctly flagged by `/readiness`
- [ ] XL story correctly asked to split
- [ ] Prompt changes (if any) committed to `internal/prompt/prompt.go` plan

### Phase 1
- [ ] `go build` and `go test` green
- [ ] Docker image builds from `docker/breakdown/Dockerfile`
- [ ] Container brings up against `zenloom-net`
- [ ] `/health`, `/readiness`, `/breakdown`, `/feedback` answer
- [ ] One full story walked through Plane manually
- [ ] TS demo deleted, README updated

### Phase 2
- [ ] Plane webhook → Windmill triggers `intake-to-cycle`
- [ ] Slack draft message posts with Approve/Reject
- [ ] Approve creates sub-issues in Plane under parent
- [ ] `/feedback` writes corresponding entry to `approved.jsonl`
- [ ] Cron `daily-digest` posts on schedule

### Phase 3
- [ ] Metabase up, read-only PG user created
- [ ] 5 dashboard panels working
- [ ] Cron control rules running
- [ ] At least one prompt refinement landed from a real diff

### Phase 4
- [ ] One full sprint on the system
- [ ] Backups taken + restore tested
- [ ] `go vet` + `golangci-lint` clean
- [ ] No `pkg/`, no unused interfaces, no globals (see `07-phase4-hardening.md`)

## "Will I regret this code?" self-review

For every Go file before committing:

- Could this be 30 lines shorter without losing meaning? If yes, cut.
- Is there a comment explaining what the code does (not why)? Delete the comment.
- Is there an interface with one impl? Delete the interface.
- Is there a config option with one valid value? Delete the option.
- Is there an error wrap that adds no info? Delete `fmt.Errorf` and return raw.
- Is there a test that only restates the implementation? Delete it.

If a reviewer can read the file top-to-bottom and understand it in 30 seconds,
ship. Otherwise, simplify.
