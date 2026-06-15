# ZenLoom — Implementation Plan

Status: draft v0.1 · 2026-06-14

Triết lý lộ trình: **validate phần rủi ro nhất trước khi dựng hạ tầng.** Phần dễ sai
nhất không phải Docker — mà là (a) chất lượng breakdown của AI và (b) team có chịu
dùng không. Đừng dựng đủ ống nước rồi mới phát hiện nước không sạch.

---

## Phase 0 — Validate breakdown (CHƯA cần hạ tầng)

**Mục tiêu:** biết AI break task có đủ tốt không, trước khi tốn công dựng stack.

- Lấy 5 story thật trong quá khứ (đủ loại: rõ, mơ hồ, lớn).
- Chạy tay prompt trong `internal/prompt/prompt.go` qua clipproxyapi (curl hoặc paste).
- Leader chấm: breakdown có đúng scope, đủ dependency, task đủ nhỏ (~1 ngày)?
- Sửa `internal/prompt/prompt.go` cho hợp domain/team đến khi đạt.

**Exit:** ≥ 4/5 story cho breakdown mà leader chỉ cần sửa nhẹ. Nếu không đạt →
ở lại Phase 0, đừng đi tiếp.

---

## Phase 1 — Core, chạy tay (≈ tuần 1)

**Mục tiêu:** một story đi hết story → tasks → cycle, dù còn thao tác tay.

- `docker network create zenloom-net`.
- Lên `plane.yml` (pin `APP_RELEASE`, đối chiếu `plane.env`).
- Lên `docker-compose.yml`, trỏ `LLM_BASE_URL` vào clipproxyapi, set `MODEL_*`.
- Cấu hình Plane: states, labels, cycles, API token (xem SPEC §10).
- Flow tay: leader gọi `/readiness` rồi `/breakdown`, đọc, sửa, tạo issue trong Plane.

**Exit:** một story chạy trọn vòng; `MODEL_*` đúng tên clipproxyapi expose;
`/readiness` chặn được story mơ hồ.

---

## Phase 2 — Orchestration + approval (≈ tuần 2)

**Mục tiêu:** intake mới tự nháp → leader duyệt trên Slack → task vào Plane.

- Lên `windmill.yml`.
- Dựng Windmill flow: `/breakdown` → **suspend** (Slack approval link) → resume →
  tạo sub-issue Plane → POST `/feedback`.
- Webhook Plane (intake, moved-to-cycle) → trigger flow.
- Cron `daily-digest` → Slack cho leader.

**Exit:** một intake thật chạy tự động tới bước approve; bản đã sửa được ghi `approved.jsonl`.

---

## Phase 3 — Metrics + feedback loop

**Mục tiêu:** nhìn được flow + bắt đầu để AI khá lên theo thời gian.

- Lên `metabase.yml`; tạo PG user read-only trên DB Plane.
- Dashboard: cycle time, throughput, WIP/assignee, blocker aging, planned vs done.
- Cron control: aging / stale / WIP (xem SPEC §7).
- Ritual feedback: mỗi 1–2 tuần diff `drafts.jsonl` vs `approved.jsonl` → cập nhật prompt.

**Exit:** dashboard chạy; có ít nhất 1 vòng refine prompt từ feedback log.

---

## Phase 4 — Hardening + adoption

**Mục tiêu:** thành thói quen của team, không phải đồ chơi của leader.

- Áp WIP limit + blocker board vào nghi thức standup.
- Theo dõi adoption: team có thật sự pull task / cập nhật state không?
- Pin lại version Plane sau khi test; backup PG + volume (bài học OpenReplay: có TTL/retention).
- Tinh chỉnh prompt taxonomy theo loại task hay sai.

**Exit:** ≥ 1 sprint đầy đủ chạy trên hệ thống, team dùng tự nhiên, không quay lại giao miệng.

---

## Rủi ro & cách giảm

| Rủi ro                               | Mức           | Giảm thiểu                                                                    |
| ------------------------------------ | ------------- | ----------------------------------------------------------------------------- |
| **Adoption** — team không dùng       | Cao           | Phase 0 chứng minh giá trị trước; giữ ceremony nhẹ; không biến thành giám sát |
| Plane version drift                  | Trung bình    | Pin cứng tag; đối chiếu `variables.env`; backup trước khi nâng                |
| Sai tên `MODEL_*` của clipproxyapi   | Trung bình    | Test `/readiness` ngay Phase 1; lỗi 404 model = sai env                       |
| JSON không hợp lệ qua proxy          | Thấp          | struct `Validate()` + retry 1 lần trong service                               |
| Metric trượt thành chấm điểm cá nhân | Cao (văn hóa) | Quy tắc cứng: không slice metric theo cá nhân (SPEC §8)                       |
