# ZenLoom — Decisions (ADR-lite)

Ghi lại các quyết định + lý do để sau này (hoặc một agent) không phải tranh luận lại.
Mỗi mục: **Quyết định → Vì sao → Đánh đổi.**

---

### D1 — AI nháp, người quyết

AI sinh draft breakdown + hiển thị; con người giữ quyết định _breakdown đúng không_
và _ai làm gì_.
**Vì sao:** review output AI là hoạt động nông hơn tự decompose; nếu giao luôn quyết
định cho AI sẽ bị automation bias và judgment của leader mòn dần.
**Đánh đổi:** vẫn tốn thời gian review — giảm bằng triage (D4).

### D2 — Readiness gate trước breakdown (anti-GIGO)

Story chưa đạt Definition of Ready thì KHÔNG sinh task, chỉ sinh clarification questions.
**Vì sao:** breakdown chỉ tốt bằng story đầu vào; vấn đề gốc của team là "story mơ hồ".
**Đánh đổi:** thêm một chặng; bù lại chặn rác từ đầu.

### D3 — Decompose theo đợt (just-in-time), không băm hết một lần

Intake size → break khi vào cycle → split khi task kẹt lúc thực thi.
**Vì sao:** rolling-wave; estimate xa thì không đáng tin, băm sớm phí công.
**Đánh đổi:** task chi tiết xuất hiện muộn hơn — chấp nhận được.

### D4 — Leader review theo triage, không review tất cả

Story well-formed/low-risk duyệt nhanh; chỉ soi kỹ cái risky (permission/version gate).
**Vì sao:** tránh biến leader thành bottleneck duyệt mọi thứ.

### D5 — Kiểm soát bằng flow, KHÔNG deadline từng task

WIP limit, aging alert, blocker board. Deadline thật chỉ ở mức sprint.
**Vì sao:** deadline micro-task → estimate sai + tạo áp lực + dev game status.
**Đánh đổi:** mất cảm giác "kiểm soát từng giờ"; đổi lại predictability thật.

### D6 — Pull model, không auto capability-matrix

Dev tự kéo task; AI chỉ gắn label level. Leader can thiệp 3 ca: high-risk→senior,
stretch task cho junior (có senior review), cân bằng WIP.
**Vì sao:** matrix tự động đóng băng người vào vai, chặn growth, lưu "blocker history"
theo cá nhân gây cảm giác giám sát.
**Đánh đổi:** assignment không tự động hoàn toàn — đúng ý đồ.

### D7 — Plane làm source of truth, pin cứng version

**Vì sao:** OSS hiện đại nhất cho dev (cycle, sub-issue, API/webhook).
**Đánh đổi:** project trẻ, breaking-change giữa release → bắt buộc pin tag + đối chiếu
`variables.env`; nếu công ty đã dùng Jira thì giữ Jira, bỏ Plane.

### D8 — Windmill thay vì n8n

**Vì sao:** code-first (test/version được) + có suspend/resume native cho bước approval.
**Đánh đổi:** ít integration dựng-sẵn hơn n8n; chấp nhận vì logic quan trọng nằm ở code.

### D9 — Dùng clipproxyapi sẵn có làm LLM gateway

Bỏ LiteLLM, trỏ thẳng `10.10.10.115:8317`. Split cheap/strong qua env `MODEL_*`.
**Vì sao:** đã triển khai sẵn, đỡ thêm một service stateful.
**Đánh đổi:** mất phần fallback/routing của LiteLLM — bù bằng env cấu hình model.

### D10 — Bỏ `response_format: json_object`

Dựa vào prompt "JSON only" + struct `Validate()` + retry 1 lần.
**Vì sao:** qua proxy không đảm bảo upstream nào cũng nhận tham số đó.
**Đánh đổi:** thỉnh thoảng tốn 1 call retry — rẻ và chắc.

### D11 — Feedback loop bằng JSONL diff

Log `drafts.jsonl` + `approved.jsonl`, định kỳ diff để refine prompt.
**Vì sao:** tín hiệu giá trị nhất là "leader sửa gì"; không có nó AI không khá lên.
**Đánh đổi:** cần một ritual thủ công định kỳ — chấp nhận.

### D12 — Hạ tầng tối thiểu, chạy tay trước

Mỗi stack 1 file `.yml`; Phase 0 validate bằng tay trước khi nối ống.
**Vì sao:** tránh over-engineering; phần rủi ro là chất lượng AI + adoption, không phải Docker.
**Đánh đổi:** ban đầu nhiều thao tác tay — đúng chủ đích để học nhanh.

### D13 — Metric không bao giờ slice theo cá nhân

**Vì sao:** metric cá nhân dễ bị game và phá văn hóa team nhanh.
**Đánh đổi:** không có "bảng xếp hạng" — đó là tính năng, không phải thiếu sót.
