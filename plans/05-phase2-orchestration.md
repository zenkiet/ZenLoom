# 05 — Phase 2: orchestration (Windmill + Slack + Plane)

Goal: an intake event in Plane triggers a Windmill flow that drafts a breakdown,
waits for Slack approval, then creates sub-issues in Plane and writes back to
`/feedback`. The Go service does NOT change in this phase (that is the point of
having Windmill, D8).

## Windmill flow: `intake-to-cycle`

Trigger: webhook from Plane on `issue.created` with label `intake`.

```
[1] receive Plane webhook
        │
[2] POST /readiness  (breakdown-service)
        │
        ├─ ready=false ──► [2a] PATCH issue → state="Needs Refinement"
        │                  [2b] POST comment with clarifications[]
        │                  END
        │
        └─ ready=true & size=XL ──► [2c] POST comment "split into smaller stories"
                                    END
        │
[3] wait for "moved to cycle" webhook  (separate flow, see below)
        │
[4] POST /breakdown                    → { draft_id, tasks[], risks[] }
        │
[5] Slack: post draft + Approve/Reject buttons → Windmill suspend
        │
        ├─ rejected: comment "draft rejected, manual breakdown" END
        │
        └─ approved (with edits):
                [6] for each task in approved.tasks[]:
                        POST Plane: create sub-issue under parent
                                state="Triage", label="ai-draft"
                                + acceptance criteria in description
                [7] move parent issue to "Todo" inside current cycle
                [8] POST /feedback { draft_id, approved }
                END
```

Why this lives in Windmill and not in Go:

- Suspend/resume is native in Windmill — `D8`. Reimplementing it in Go would be
  a half-baked job queue.
- Plane API integration is glue: many small idempotent HTTP calls. Windmill
  scripts are the right granularity.
- If the flow needs to be tweaked (states renamed, labels changed) the team
  edits a Windmill script, not Go code + redeploy.

## Two Plane webhooks needed (SPEC §10)

| Event | Goes to | Filter |
|---|---|---|
| `issue.created` | `intake-to-cycle` start | label includes `intake` |
| `issue.updated` (cycle_id set) | continuation step `[3]` | from null to non-null |

Use Windmill's "webhook trigger" feature. Authenticate with a shared header
(`X-Plane-Token`) set in Plane and a Windmill secret variable.

## Slack approval shape

One Slack message in the team channel:

```
:robot_face: Draft for #PROJ-123 — "Add CSV export to reports"
size: M · 6 tasks · 1 risk
[ ] ui-component: ExportButton (S, junior)
[ ] service: ExportService (M, middle)
... (collapsed if >8)

[ Approve ]  [ Edit & Approve ]  [ Reject ]
```

- Approve: resumes flow with `tasks` unchanged.
- Edit & Approve: opens a Slack modal with a textarea preloaded with the JSON
  draft; on submit, resume with edited JSON. Cheap, effective. No FE.
- Reject: resume with `{ rejected: true }`.

If the team complains the textarea is brutal: that is the trigger to consider
a FE (see `01-architecture.md`). Not before.

## Cron jobs in Windmill (control rules from SPEC §7)

Daily at 09:00 local:

- `daily-digest` — count of WIP per assignee, top 3 oldest blockers, count of
  stale tasks → one Slack message to the leader.
- `aging-check` — issues `in-progress > 1.5 days` without state change → ping
  Slack channel: "consider splitting or marking blocker".
- `stale-check` — issues without any update > 2 days → ping owner via Slack DM.
- `wip-check` — assignee with `in-progress` > 2 → flag in digest.

All read Plane via the read-only Postgres user from Phase 3 (or via Plane REST
if Phase 3 isn't done yet — slower, fine).

## Idempotency

Windmill flows must be safe to re-run:

- Use the Plane issue id as the natural key when creating sub-issues. Before
  creating, check existing children with `label=ai-draft` to avoid duplicates.
- `/feedback` is append-only — re-runs add a second `approved.jsonl` entry,
  which we accept. The diff ritual handles duplicates.

## Secrets / variables in Windmill

- `PLANE_API_TOKEN` — admin token from Plane
- `PLANE_BASE_URL` — internal URL of Plane proxy
- `BREAKDOWN_BASE_URL` — `http://breakdown-service:8080`
- `SLACK_BOT_TOKEN` — for chat.postMessage + views.open
- `SLACK_CHANNEL_REVIEW` — the channel id for drafts

All as Windmill variables (encrypted), not env vars on the host.

## Exit criteria (PLAN §2)

- A real intake event in Plane runs the flow to "wait for cycle".
- Moving the issue into a cycle triggers `/breakdown` and posts the Slack draft.
- Leader clicks Approve; sub-issues appear in Plane under the parent.
- `approved.jsonl` gets a new entry that pairs with the matching `draft_id`.
