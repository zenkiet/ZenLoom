# ZenLoom — Technical Spec

Status: draft v0.1 · 2026-06-14

## 1. Scope

**In:** story intake → readiness gate → AI task breakdown → leader review → tạo
issue/sub-issue + gán cycle trong Plane → flow control (WIP/aging/blocker) → metrics
→ feedback loop để cải thiện prompt.

**Non-goals (cố ý không làm):**

- Không tự assign task cho người cụ thể. AI chỉ gợi ý _level_.
- Không đặt deadline lên từng micro-task.
- Không có leaderboard/metric chấm điểm cá nhân.
- AI không tạo task thẳng vào sprint mà không qua review.

## 2. Nguyên tắc

1. AI nháp, người quyết. Hai quyết định người giữ: _breakdown đúng không_ + _ai làm_.
2. Decompose theo đợt (just-in-time), không băm hết một lần.
3. Anti-GIGO: story chưa "ready" thì KHÔNG sinh task — chỉ sinh clarification questions.
4. Kiểm soát bằng flow (WIP, aging, blocker), không bằng deadline từng task.
5. Giao việc theo pull model. AI chỉ gắn label level, không auto-assign.
6. Feedback loop: log bản AI nháp vs bản leader approve → định kỳ refine prompt.
7. Hạ tầng tối thiểu, chạy tay trước rồi mới automate.

## 3. Components

| Component         | Tech                            | Ghi chú                                         |
| ----------------- | ------------------------------- | ----------------------------------------------- |
| Plane             | self-host, pinned `APP_RELEASE` | source of truth; API + webhook                  |
| breakdown-service | Go 1.26 stdlib                  | `/readiness` `/breakdown` `/feedback` `/health` |
| Windmill          | server + worker + pg            | flow + approval (suspend/resume)                |
| clipproxyapi      | có sẵn `10.10.10.115:8317`      | OpenAI-compatible `/v1/chat/completions`        |
| Metabase          | + pg riêng                      | đọc read-only PG của Plane                      |

## 4. Flow 6 chặng

1. **Intake** — webhook Plane (label `intake`) → Windmill gọi `/readiness`.
   - `ready=false` → comment clarification questions vào issue, set state _Needs Refinement_. **Dừng.**
   - `size=XL` → comment yêu cầu tách thành nhiều story trước khi vào cycle.
2. **Breakdown** — issue được kéo vào cycle (webhook) → Windmill gọi `/breakdown`.
3. **Leader review** — Windmill **suspend**, gửi Slack approval link. Leader approve/sửa.
   - resume → loop `tasks[]` tạo sub-issue ở state _Triage_ → chuyển _Todo_ trong cycle.
   - POST bản đã sửa về `/feedback`.
4. **Execution** — pull model: dev tự kéo card top cột của mình.
5. **Control** — cron Windmill: aging / WIP / blocker → ping Slack (xem §7).
6. **Metrics + digest** — Metabase dashboard + cron digest sáng cho leader.

## 5. Data contracts

### 5.1 Readiness (`POST /readiness`)

Request: `{ "story": "<markdown story>" }`
Response:

```json
{
  "ready": true,
  "size": "S | M | L | XL",
  "missing": ["string"],
  "clarifications": ["string"]
}
```

### 5.2 Breakdown (`POST /breakdown`)

Request: `{ "story": "<ready story>" }`
Response (`draft_id` được service tự sinh + log vào `drafts.jsonl`):

```json
{
  "draft_id": "uuid",
  "story_summary": "string",
  "tasks": [
    {
      "title": "string",
      "type": "ui-component | service | state | form | route-permission | table-pagination | model-typing | api-integration | test | refactor | docs",
      "complexity": "S | M | L",
      "acceptance_criteria": ["string"],
      "test_requirements": ["string"],
      "dependencies": ["string"],
      "suggested_level": "junior | middle | senior"
    }
  ],
  "risks": ["string"]
}
```

### 5.3 Feedback (`POST /feedback`)

Request: `{ "draft_id": "uuid", "approved": { ...bản breakdown leader đã sửa... } }`
→ append vào `approved.jsonl`. Dùng để diff với `drafts.jsonl`.

## 6. breakdown-service

- LLM call qua clipproxyapi (`${LLM_BASE_URL}/v1/chat/completions`, Bearer `${LLM_API_KEY}`).
- `/readiness` dùng `MODEL_CHEAP`, `/breakdown` dùng `MODEL_STRONG`.
- **Không** dùng `response_format: json_object` (qua proxy không đảm bảo). Thay bằng:
  prompt "JSON only" → strip ` ``` ` → `json.Unmarshal` → struct `Validate()` →
  retry 1 lần kèm lỗi validation. Fail lần 2 → trả 502.
- Per-request LLM timeout 60s; server graceful shutdown 65s.
- Prompt nằm trong `internal/prompt/prompt.go` (readiness + breakdown taxonomy Angular).

## 7. Control rules (flow, không deadline)

| Rule          | Ngưỡng                                 | Hành động                                 |
| ------------- | -------------------------------------- | ----------------------------------------- |
| WIP limit     | tối đa 2 task in-progress / người      | flag khi vượt; ép đóng trước khi nhận mới |
| Stuck task    | in-progress > 1.5 ngày không đổi state | ping → tách nhỏ hoặc nêu blocker          |
| Stale task    | không update > 2 ngày                  | ping owner                                |
| Blocker aging | label `blocked`, `now() - updated_at`  | lên blocker board, escalate theo tuổi     |

Deadline thật chỉ ở mức **cycle/sprint boundary**, không ở task lẻ.

## 8. Metrics (Metabase)

Tạo PG user **read-only** trên DB Plane. Dashboard:

- Cycle time: `completed_at - started_at` theo issue done.
- Throughput: số item done / cycle.
- WIP theo assignee: count state=in-progress group by assignee.
- Blocker aging: label=blocked, `now() - updated_at`.
- Predictability: planned vs completed / cycle, spillover rate.

**Quy tắc cứng:** không bao giờ làm panel kiểu "ai đóng nhiều ticket / commit nhiều
nhất". Metric chỉ dùng phát hiện vấn đề hệ thống, không chấm điểm cá nhân.

## 9. Feedback loop

- `/breakdown` log `{draft_id, story, draft}` → `drafts.jsonl`.
- `/feedback` log `{draft_id, approved}` → `approved.jsonl`.
- Ritual mỗi 1–2 tuần: diff hai file, xem leader hay sửa gì (thiếu dependency? sai type?
  task quá to?), nhét pattern vào few-shot trong `internal/prompt/prompt.go`.

## 10. Plane config cần set tay

- States: `Backlog → Needs Refinement → Triage → Todo → In Progress → In Review → Done` (+ `Blocked`).
- Labels: `intake`, `blocked`, `ai-draft`.
- Cycles bật cho project (sprint).
- Webhook → Windmill: issue created (intake), issue moved to cycle.
- API token cho Windmill (tạo issue, set state).

## 11. Config / env

- `breakdown-service`: `.env` ở repo root (xem `README.md` env table).
- `plane`: `docker/plane/plane-app/plane.env`.
- `windmill`: `docker/windmil/windmil.env`.
- `metabase`: `docker/metabase/.env`.

Khóa quan trọng: `LLM_BASE_URL`, `LLM_API_KEY`, `MODEL_STRONG`, `MODEL_CHEAP`,
`APP_RELEASE` (pin Plane).
