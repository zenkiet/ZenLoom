# 07 — Phase 4: hardening + adoption

Goal: ZenLoom becomes a habit, not a toy. The system survives a person being
out for a week. PLAN §4 + risk register.

## Adoption checks (people, not infra)

- Standup includes a 2-minute look at the Plane board (states, blockers).
- Devs **pull** cards from the top of their level column; no leader hands out
  tasks (D6).
- WIP limit is real: a dev with 2 in-progress cannot pick up a third without
  closing one.
- Blocker board is visited every day. Anything older than 3 days gets a name
  attached to "what unblocks this".

Signal that this is failing:

- Devs ask "what should I work on" instead of pulling. → leader is still acting
  as dispatcher.
- Issues sit in `Triage` forever. → review isn't happening; reduce queue size
  by tightening readiness or limiting draft creation.
- Slack drafts get rubber-stamped. → expected at first; if it persists, the
  prompts are good enough or the team isn't reviewing. Sample a few manually.

## Operational

### Backups

Plane Postgres + uploads volume + Windmill Postgres. Daily `pg_dump` to a host
folder, weekly rsync to off-host. Lesson from `PLAN.md` (OpenReplay TTL):
nothing is forever.

```bash
docker exec plane-db pg_dump -U plane plane | gzip > "$BAK/plane-$(date +%F).sql.gz"
docker exec metabase_db pg_dump -U metabase metabase | gzip > "$BAK/metabase-$(date +%F).sql.gz"
docker exec windmill_db pg_dump -U postgres windmill | gzip > "$BAK/windmill-$(date +%F).sql.gz"
```

Retention: 14 daily, 8 weekly. Anything older drops.

### Version pinning

- Plane: keep `APP_RELEASE` pinned. Upgrade behind a Saturday-morning
  maintenance window. Before upgrade: backup, read release notes for
  schema changes, snapshot env file.
- Windmill: pin `WM_TAG` to a known good tag, not `latest`.
- Go: pin `golang:1.23-alpine` in Dockerfile.

### Health checks

`/health` is already in the service. Add a Docker `healthcheck`:

```yaml
healthcheck:
  test: ["CMD", "/breakdown", "-healthcheck"] # if we add a self-check flag
  interval: 30s
  timeout: 3s
  retries: 3
```

Or simpler: `wget -qO- http://localhost:8080/health` if `wget` is in the image.
Distroless doesn't have it — easiest is to leave it off and rely on Windmill's
liveness probe via cron.

### Log retention

`slog` JSON to stdout. Docker `json-file` driver with `max-size=20m, max-file=10`
(matches Windmill's setup).

## Prompt taxonomy refinement (continuation of D11)

Track common task types not yet in the enum. If a real pattern emerges (e.g.
`migration` for DB schema work, `infra` for compose changes), add it to:

1. `internal/breakdown/types.go` valid set
2. `internal/prompt/prompt.go` enum list
3. Run Phase 0 fixtures again

Do not add types speculatively. Three real occurrences is the trigger.

## "Senior, not complicated" review pass

Before declaring Phase 4 done, do a single pass of the codebase against these
checks (matches `golang-code-style`, `golang-design-patterns`, `golang-naming`):

- [ ] No `pkg/` directory unless something is imported from outside this repo.
- [ ] No interface defined that has only one implementation.
- [ ] No `init()` outside of `main` package.
- [ ] No global mutable state (the JSONL store is the only writer, behind a mutex).
- [ ] No third-party logging library.
- [ ] Comments only on exported funcs and non-obvious branches.
- [ ] Each `internal/<pkg>` is < 300 lines.
- [ ] `go vet ./...` clean. `golangci-lint run` clean (see Phase 4 CI below).

## Light CI (one workflow)

`.github/workflows/ci.yml` (or local Drone, doesn't matter):

- `go build ./...`
- `go test ./...`
- `golangci-lint run`
- build docker image but do not push

Run on PR + main push. No release pipeline, no goreleaser. We ship via
`docker compose build`.

## Exit criteria (PLAN §4)

- One full sprint completed using ZenLoom end-to-end.
- Adoption is real (see "Adoption checks").
- Backups verified by restoring once into a scratch instance.
- Prompt has been refined at least twice from feedback diffs.
- No critical bug for 2 weeks.
