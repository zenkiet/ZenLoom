# 06 — Phase 3: metrics + feedback loop

Goal: visibility into the flow and a regular ritual to improve prompts.
**Hard rule:** no metric is ever sliced per individual (D13, SPEC §8).

## Metabase setup

- Already in `docker/metabase/docker-compose.yml`. Bring up after Phase 2.
- Create a **read-only** Postgres user on the Plane database:

```sql
-- run inside Plane's plane-db container, as superuser
CREATE USER metabase_ro WITH PASSWORD '...';
GRANT CONNECT ON DATABASE plane TO metabase_ro;
GRANT USAGE ON SCHEMA public TO metabase_ro;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO metabase_ro;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
  GRANT SELECT ON TABLES TO metabase_ro;
```

- Add `loop_net` to `docker/metabase/docker-compose.yml` (already present) and
  ensure Plane's `plane-db` is reachable from the `metabase` container.

## Dashboards (Metabase)

Five panels, one dashboard. Keep boring on purpose.

1. **Cycle time** — for each `issue` in a closed cycle: `completed_at - started_at`,
   median + p90.
2. **Throughput** — count of `state=Done` per cycle, last 6 cycles.
3. **WIP by state** — current count grouped by state. No `group by assignee`.
4. **Blocker aging** — issues with `label=blocked`, `now() - updated_at` as a
   histogram. Highlight > 3 days.
5. **Predictability** — planned (items added to cycle) vs completed per cycle,
   plus spillover (items moved to next cycle).

Anything that resembles "tickets closed per person" is **rejected**. If
leadership asks for it: point at D13 and say no.

## Cron control rules (SPEC §7)

Already covered in `05-phase2-orchestration.md`. Re-check thresholds with real
data after one cycle.

## Feedback loop ritual (D11)

Every 1–2 weeks, leader (or anyone) runs a tiny script that joins
`drafts.jsonl` and `approved.jsonl` by `draft_id` and prints the diff.

This is a 30-line Go program at `cmd/diffdrafts/`:

```go
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

type row struct {
	DraftID  string          `json:"draft_id"`
	Draft    json.RawMessage `json:"draft"`
	Approved json.RawMessage `json:"approved"`
}

func main() {
	dir := flag.String("dir", "./data", "data directory")
	flag.Parse()
	drafts := load(*dir + "/drafts.jsonl", "draft")
	approved := load(*dir + "/approved.jsonl", "approved")
	for id, d := range drafts {
		a, ok := approved[id]
		if !ok {
			continue
		}
		fmt.Printf("--- draft %s\n", id)
		printPretty(d)
		fmt.Printf("--- approved\n")
		printPretty(a)
		fmt.Println()
	}
}

func load(path, key string) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for s.Scan() {
		var env struct {
			DraftID string                     `json:"draft_id"`
			Fields  map[string]json.RawMessage `json:"-"`
		}
		raw := s.Bytes()
		_ = json.Unmarshal(raw, &env)
		var all map[string]json.RawMessage
		_ = json.Unmarshal(raw, &all)
		if v, ok := all[key]; ok && env.DraftID != "" {
			out[env.DraftID] = v
		}
	}
	return out
}

func printPretty(r json.RawMessage) {
	var v any
	_ = json.Unmarshal(r, &v)
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}
```

Output is meant to be read by humans, not parsed. The point is "what did
leader actually change", which becomes the seed for refining
`internal/prompt/prompt.go`.

## Refining prompts from diffs

After each ritual, write down 1–3 patterns observed (e.g. "leader keeps adding
`route-permission` task when story touches a protected route"). For each
pattern:

- Update `internal/prompt/prompt.go` with a sharper instruction or a one-line
  few-shot example.
- Re-run Phase 0 stories through the new prompt to make sure scores didn't
  regress.

Commit message convention: `prompt: <pattern>` so the history of prompt drift
stays readable.

## Exit criteria (PLAN §3)

- Metabase dashboard live with the 5 panels.
- Cron control jobs running and producing Slack messages.
- At least one prompt refinement landed from a real feedback diff.
