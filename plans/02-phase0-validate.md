# 02 — Phase 0: validate the breakdown (no infra yet)

Goal: prove the prompts produce useful breakdowns **before** writing any Go.

Why this comes first: the riskiest part of ZenLoom is not Docker or Go, it is
"does the AI actually break stories well enough that leader saves time" (PLAN §0,
D2, D12). If the prompts fail here, infra is wasted.

## Inputs

- 5 real stories from the team's past 2–3 sprints. Mix:
  - 2 well-formed (acceptance criteria, API contract, Figma)
  - 2 vague (no AC, missing contract, ambiguous scope)
  - 1 oversized (multi-feature, should come back as `XL` → split)
- `clipproxyapi` reachable at `http://10.10.10.115:8317`, valid `MODEL_*` names.

## How (manual, by hand)

For each story, run two `curl` calls against the proxy with the prompts in
`internal/prompt/prompt.go`. One call per stage. No Windmill, no Plane.

```bash
# readiness, cheap model
curl -s "$LLM_BASE_URL/v1/chat/completions" \
  -H "Authorization: Bearer $LLM_API_KEY" \
  -H 'Content-Type: application/json' \
  -d @- <<JSON
{
  "model": "$MODEL_CHEAP",
  "temperature": 0.2,
  "messages": [
    { "role": "system", "content": "<SystemReadiness from internal/prompt/prompt.go>" },
    { "role": "user",   "content": "<story markdown here>" }
  ]
}
JSON

# breakdown, strong model — only if readiness.ready == true
curl -s "$LLM_BASE_URL/v1/chat/completions" \
  -H "Authorization: Bearer $LLM_API_KEY" \
  -H 'Content-Type: application/json' \
  -d @- <<JSON
{
  "model": "$MODEL_STRONG",
  "temperature": 0.2,
  "messages": [
    { "role": "system", "content": "<SystemBreakdown from internal/prompt/prompt.go>" },
    { "role": "user",   "content": "<ready story markdown here>" }
  ]
}
JSON
```

Save each `(story, readiness output, breakdown output)` triple as a markdown
file in a scratch folder (not committed). This becomes the seed for the
feedback loop later.

## Leader rubric (cheap, opinionated)

For each story, leader scores breakdown 0–3:

- **0** — wrong scope or hallucinated requirements
- **1** — recognizable but needs heavy editing (>50% rewrite)
- **2** — usable, light edits (rewording, one missing dep)
- **3** — would ship as-is

Track in a single sheet/markdown table:

| story | size | ready? | leader score | top issue if <3 |
| ----- | ---- | ------ | ------------ | --------------- |

## Things to tune in `internal/prompt/prompt.go` if scores are low

- Story type missing → add `type` enum entries (e.g. `migration`, `infra`).
- Tasks too big → tighten "~1 day or less, split otherwise" wording + give an
  example.
- Missing deps → require `dependencies[]` to include API/contract names.
- Hallucinated state mgmt → forbid technology names not present in the story.
- Wrong level guess → describe what `junior/middle/senior` means in this team.

Iterate on prompts only; do not add code. Prompts live in `internal/prompt/`.

## Exit criteria (PLAN §0)

- ≥ 4 out of 5 stories score ≥ 2 (leader confirms "light edits").
- Readiness gate correctly flags the 2 vague stories.
- Oversized story comes back `size=XL` and is asked to split.

If exit fails: stay in Phase 0. Do NOT advance. This is the most important
gate in the whole plan.

## Side artifacts to keep

- The 5 stories (sanitized) → become the regression set in Phase 1.
- The prompt edits → become the v1 of `internal/prompt/*.go`.
- Anything leader fixed manually → first entries of the future `approved.jsonl`.
