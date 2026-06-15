# ZenLoom — Operator Guide

Hướng dẫn từ A → Z để dựng full stack ZenLoom: **Plane → Windmill → Metabase →
breakdown-service** trên 1 host, share chung 1 docker network.

> Tài liệu này không lo việc cài đặt OS-level (Docker, Docker Compose, Go, jq,
> psql...). Mặc định bạn đã có đủ. Mọi thứ còn lại đều có trong file này.

---

## 0. Trước khi bắt đầu

### 0.1 Điều kiện cần

- Docker Engine 24+ và Docker Compose v2.
- Một domain hoặc IP nội bộ ổn định cho mỗi service (gợi ý: subdomain riêng).
- Một LLM gateway OpenAI-compatible (mặc định: `clipproxyapi`).
- Slack workspace + quyền tạo Slack app (cho Phase 2).
- Quyền `sudo` trên host (chỉ để mở port < 1024 nếu cần).

### 0.2 Sơ đồ port + URL (ví dụ tham khảo)

| Service              | Container        | Host port | URL gợi ý                       |
| -------------------- | ---------------- | --------- | ------------------------------- |
| Plane (proxy)        | `plane-proxy`    | `8080`    | `https://plane.example.com`     |
| Windmill (caddy)     | `caddy`          | `8000`    | `https://windmill.example.com`  |
| Metabase             | `metabase`       | `3000`    | `https://metabase.example.com`  |
| breakdown-service    | `breakdown-svc`  | `8081`    | nội bộ, không cần expose        |
| Plane Postgres       | `plane-db`       | —         | nội bộ, dùng cho Metabase RO    |
| Windmill Postgres    | `db`             | —         | nội bộ                          |
| Metabase Postgres    | `metabase_db`    | —         | nội bộ                          |

> Đứng sau một reverse proxy chung (Caddy/Traefik/nginx) cho 3 URL public là
> cách sạch nhất. Trong tài liệu này dùng port mapping trực tiếp cho gọn.

### 0.3 Triết lý setup

1. **Phase tuần tự, không nhảy cóc.** Plane chạy ngon → mới đến Windmill →
   mới đến Metabase → mới nối service. Mỗi bước có smoke test.
2. **Cùng 1 docker network external `zenloom-net`.** Tất cả service nói chuyện
   nội bộ qua DNS Docker, không expose thừa.
3. **Backup trước khi nâng version.** Plane là project trẻ, breaking change
   xảy ra giữa các release. Pin tag (`APP_RELEASE`) là bắt buộc.
4. **Không commit secret.** Mọi file `.env` đều đã có trong `.gitignore`.

### 0.4 Quy ước trong tài liệu

- `$REPO` = thư mục clone repo này (vd: `/opt/zenloom`).
- Mọi lệnh `docker compose` chạy từ `$REPO` trừ khi nói khác.
- Tên biến `${...}` lấy từ file `.env` tương ứng.

---

## 1. Network chung

Tạo 1 lần cho host. Mọi stack sẽ join vào network này.

```bash
docker network create zenloom-net
docker network ls | grep zenloom-net
```

> Nếu đã có rồi, lệnh sẽ báo lỗi tên trùng — bỏ qua.

---

## 2. Plane (source of truth)

### 2.1 Cấu hình env

File: `$REPO/docker/plane/plane-app/plane.env`

Sửa các giá trị sau (giữ nguyên phần còn lại):

```env
APP_DOMAIN=plane.example.com
APP_RELEASE=v1.3.1          # PIN cứng, đừng dùng latest

WEB_URL=https://${APP_DOMAIN}
CORS_ALLOWED_ORIGINS=https://${APP_DOMAIN}

LISTEN_HTTP_PORT=8080
LISTEN_HTTPS_PORT=8443

POSTGRES_PASSWORD=<đặt password mạnh>
SECRET_KEY=<openssl rand -hex 32>
LIVE_SERVER_SECRET_KEY=<openssl rand -hex 32>

# Webhook IP allowlist — cho phép Windmill bên trong network gọi vào Plane
WEBHOOK_ALLOWED_HOSTS=windmill_server,caddy
```

> `DATABASE_URL`, `REDIS_URL`, `AMQP_URL` sẽ được generate từ các biến khác —
> chỉ điền nếu muốn override.

### 2.2 Mở compose

Hiện tại file compose Plane đặt tại `docker/plane/plane-app/docker-compose.yaml`
và đang dùng network `loop_net`. Đổi thành `zenloom-net` để thống nhất:

```bash
# patch network name
sed -i.bak 's/loop_net/zenloom-net/g' docker/plane/plane-app/docker-compose.yaml
```

Xác minh:

```bash
grep -n "zenloom-net" docker/plane/plane-app/docker-compose.yaml
```

### 2.3 Bring up

```bash
cd $REPO/docker/plane/plane-app
docker compose --env-file plane.env up -d
docker compose --env-file plane.env ps
```

Quan sát log đến khi `migrator` exit 0 và `api` healthy:

```bash
docker compose --env-file plane.env logs -f api worker beat-worker
```

### 2.4 Khởi tạo workspace + admin

1. Mở `https://plane.example.com` → tạo super-admin (email + password).
2. Tạo Workspace (vd `engineering`).
3. Tạo Project trong workspace (vd `web-app`).

### 2.5 Cấu hình bắt buộc cho ZenLoom (theo `SPEC.md §10`)

#### 2.5.1 States

Vào **Project settings → States**. Đảm bảo có đúng các state sau, theo thứ
tự nhóm:

| Group        | State              |
| ------------ | ------------------ |
| Backlog      | Backlog            |
| Unstarted    | Needs Refinement   |
| Unstarted    | Triage             |
| Unstarted    | Todo               |
| Started      | In Progress        |
| Started      | In Review          |
| Started      | Blocked            |
| Completed    | Done               |

#### 2.5.2 Labels

Vào **Project settings → Labels**. Tạo 3 label:

- `intake`     (màu xám) — trigger cho readiness check.
- `ai-draft`   (màu xanh nhạt) — đánh dấu sub-issue do AI sinh.
- `blocked`    (màu đỏ) — gắn khi bị block.

#### 2.5.3 Cycles

Vào **Project → Cycles**. Bật module Cycles. Tạo cycle đầu tiên (vd 1 tuần).

#### 2.5.4 API token

Vào **Workspace settings → API tokens** → Generate token (label
`zenloom-windmill`). **Copy ngay, không xem lại được.** Lưu vào trình quản lý
secrets — sẽ paste vào Windmill ở Phase 2.

#### 2.5.5 Webhooks (sẽ kích hoạt ở Phase 2)

Vào **Workspace settings → Webhooks**. Tạm chưa tạo. Ghi nhớ sẽ cần 2 webhook:

| Event              | Endpoint (sẽ điền sau)                                      |
| ------------------ | ----------------------------------------------------------- |
| `issue.created`    | `https://windmill.example.com/api/w/main/jobs/run/p/...`    |
| `issue.updated`    | (cùng URL, filter `cycle_id null → not-null`)               |

### 2.6 Smoke test

```bash
curl -s https://plane.example.com/api/health/
# {"status":"ok",...}
```

Tạo issue tay trong UI, gắn label `intake`. Đảm bảo issue hiển thị trong
Backlog. Plane đã sẵn sàng.

### 2.7 Backup ngay sau lần setup đầu

```bash
docker exec plane-db pg_dump -U plane plane | gzip > backups/plane-init.sql.gz
```

> Giữ snapshot này như checkpoint khi nâng version sau.

---

## 3. Windmill (orchestration + approval)

### 3.1 Cấu hình env

File `$REPO/docker/.env` (đã có sẵn — review và đặt giá trị):

```env
DATA_PATH=./data
WM_TAG=latest                       # nên pin tag cố định khi đã ổn
WM_BASE_URL=https://windmill.example.com
WM_PORT=8000
DATABASE_URL=postgres://postgres:windmill@db:5432/windmill?sslmode=disable
```

> `DATABASE_URL` ở đây trỏ vào Postgres của Windmill (`db` service trong
> `windmil.yml`), không phải Plane.

### 3.2 Bring up

```bash
cd $REPO/docker
docker compose -f windmil.yml --env-file .env up -d
docker compose -f windmil.yml --env-file .env ps
```

### 3.3 Khởi tạo admin

1. Mở `https://windmill.example.com` → tạo super-admin.
2. Vào **Workspace** → tạo workspace `main`.
3. Vào **Users** → invite các thành viên cần edit flow.

### 3.4 Thêm Variables + Resources

Vào **Variables** (encrypted) — thêm:

| Key                       | Value                                  |
| ------------------------- | -------------------------------------- |
| `PLANE_API_TOKEN`         | token sinh ở §2.5.4                    |
| `PLANE_BASE_URL`          | `http://plane-proxy` (internal DNS)    |
| `PLANE_WORKSPACE_SLUG`    | vd `engineering`                       |
| `PLANE_PROJECT_ID`        | UUID của project (lấy từ URL Plane)    |
| `BREAKDOWN_BASE_URL`      | `http://breakdown-svc:8080` (Phase 4)  |
| `SLACK_BOT_TOKEN`         | `xoxb-...` (Phase 2 §5)                |
| `SLACK_CHANNEL_REVIEW`    | channel ID nơi đăng draft              |
| `SLACK_SIGNING_SECRET`    | từ Slack app                           |

> Bí mật để ở Variables → encrypted, KHÔNG dùng env host.

### 3.5 Tạo Webhook trigger (Phase 2)

Vào **Triggers → Webhook** trong Windmill. Tạo 2 webhook (chưa link với
Plane ngay):

1. `intake` — handle `issue.created` from Plane.
2. `moved-to-cycle` — handle `issue.updated` (cycle_id transition).

Copy URL của 2 webhook này. Quay lại Plane §2.5.5 → tạo Webhook với:

- **URL**: webhook URL của Windmill.
- **Secret**: dùng `X-Plane-Token`, value = chuỗi random; lưu vào Windmill
  Variable `PLANE_WEBHOOK_SECRET`. Validate trong script đầu tiên của flow.

### 3.6 Smoke test

```bash
curl -s -X POST https://windmill.example.com/api/version
# version string + commit
```

Trong UI: vào **Scripts → New** → viết 1 script TypeScript trả `"hello"` →
Run. Nếu chạy được, worker hoạt động.

---

## 4. Metabase (metrics)

### 4.1 Tạo compose file

Hiện `docker/metabase.yml` rỗng. Tạo nội dung sau:

```yaml
services:
  metabase:
    image: metabase/metabase:${METABASE_TAG:-latest}
    container_name: metabase
    restart: ${RESTART_POLICY:-unless-stopped}
    networks: [zenloom-net]
    ports:
      - "${METABASE_PORT:-3000}:3000"
    environment:
      MB_DB_TYPE: postgres
      MB_DB_DBNAME: metabase
      MB_DB_PORT: 5432
      MB_DB_USER: metabase
      MB_DB_PASS: ${METABASE_DB_PASSWORD:-metabase}
      MB_DB_HOST: metabase_db
    depends_on:
      metabase_db:
        condition: service_healthy
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:3000/api/health"]
      interval: 30s
      timeout: 5s
      retries: 5

  metabase_db:
    image: postgres:18-alpine
    container_name: metabase_db
    restart: ${RESTART_POLICY:-unless-stopped}
    networks: [zenloom-net]
    environment:
      POSTGRES_USER: metabase
      POSTGRES_DB: metabase
      POSTGRES_PASSWORD: ${METABASE_DB_PASSWORD:-metabase}
    volumes:
      - ${DATA_PATH:-./data}/metabase/pg:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U metabase"]
      interval: 10s
      timeout: 5s
      retries: 5

networks:
  zenloom-net:
    external: true
```

Thêm/đảm bảo trong `docker/.env`:

```env
METABASE_TAG=v0.50.0          # pin tag
METABASE_PORT=3000
METABASE_DB_PASSWORD=<đặt mạnh>
```

### 4.2 Bring up

```bash
cd $REPO/docker
docker compose -f metabase.yml --env-file .env up -d
docker compose -f metabase.yml --env-file .env logs -f metabase
```

Đợi đến khi log thấy `Metabase Initialization COMPLETE`.

### 4.3 Tạo PG user **read-only** trên DB Plane

Quy tắc cứng: Metabase **chỉ đọc**, không bao giờ ghi vào DB Plane.

```bash
docker exec -it plane-db psql -U plane -d plane <<'SQL'
CREATE USER metabase_ro WITH PASSWORD 'CHANGE_ME_STRONG';
GRANT CONNECT ON DATABASE plane TO metabase_ro;
GRANT USAGE ON SCHEMA public TO metabase_ro;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO metabase_ro;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
  GRANT SELECT ON TABLES TO metabase_ro;
SQL
```

Verify:

```bash
docker exec -it plane-db psql -U metabase_ro -d plane -c '\dt' | head
```

### 4.4 Kết nối Metabase → Plane DB

Trong Metabase UI:

1. Tạo super-admin (email + password).
2. **Admin → Databases → Add database**:
   - Type: **PostgreSQL**
   - Display name: `Plane`
   - Host: `plane-db` (DNS nội bộ trong `zenloom-net`)
   - Port: `5432`
   - Database name: `plane`
   - Username: `metabase_ro`
   - Password: như §4.3
3. Save → Sync schema.

### 4.5 Dashboard (5 panel, không slice theo cá nhân)

Tạo 1 Dashboard tên `ZenLoom — Flow Health`. Add 5 question:

| #   | Tên question          | Câu hỏi                                                              |
| --- | --------------------- | -------------------------------------------------------------------- |
| 1   | Cycle time            | Median + p90 của `completed_at - started_at` cho mỗi issue Done.     |
| 2   | Throughput / cycle    | Count Done theo `cycle_id`, last 6 cycles.                           |
| 3   | WIP by state          | Count issue group by state (KHÔNG group by assignee).                |
| 4   | Blocker aging         | Histogram `now() - updated_at` với label `blocked`.                  |
| 5   | Predictability        | Planned vs completed mỗi cycle + spillover rate.                     |

> Bất kỳ panel nào "tickets closed per person" hoặc tương đương đều **REJECT**.
> Quy tắc cứng (`DECISIONS.md` D13).

### 4.6 Backup Metabase config

```bash
docker exec metabase_db pg_dump -U metabase metabase | gzip \
  > backups/metabase-init.sql.gz
```

---

## 5. breakdown-service

### 5.1 File compose ở repo root

File `$REPO/docker-compose.yml` đã viết sẵn. Đảm bảo network là
`zenloom-net`:

```bash
grep -n "zenloom-net" docker-compose.yml
```

### 5.2 Env

File `$REPO/.env` (đã có sẵn, fill 4 biến quan trọng):

```env
LLM_BASE_URL=http://10.10.10.115:8317
LLM_API_KEY=<key của clipproxyapi nếu có>
MODEL_STRONG=claude-sonnet-4-5
MODEL_CHEAP=claude-haiku-4-5
```

### 5.3 Build + up

```bash
cd $REPO
docker compose up -d --build
docker compose ps
docker compose logs -f breakdown-service
```

Phải thấy log JSON:

```json
{"level":"INFO","msg":"listening","addr":":8080"}
```

### 5.4 Đăng ký vào DNS nội bộ của Windmill

Vì service join `zenloom-net`, Windmill có thể gọi `http://breakdown-svc:8080`.
Kiểm tra:

```bash
docker exec windmill_worker curl -s http://breakdown-svc:8080/health
# {"ok":true}
```

> Nếu container name khác `breakdown-svc`, sửa `BREAKDOWN_BASE_URL` trong
> Windmill Variables (§3.4).

### 5.5 Smoke test full đường readiness → breakdown → feedback

Xem hướng dẫn chi tiết trong `README.md → Tutorial`. Thực hiện 1 lần để
chắc chắn LLM proxy nhận `MODEL_*` đúng tên.

```bash
curl -s localhost:8081/health | jq .
curl -s localhost:8081/readiness -H 'content-type: application/json' \
  -d '{"story":"add search bar"}' | jq .
```

> Nếu lỗi `502 llm 404`: tên model sai. Đối chiếu danh sách model
> `clipproxyapi` expose.

---

## 6. Nối các phần (Phase 2)

Toàn bộ thiết kế flow đã có trong `plans/05-phase2-orchestration.md`. Tóm tắt
các bước nối ống:

### 6.1 Slack app

1. Tạo Slack app tại https://api.slack.com/apps → from scratch.
2. **OAuth & Permissions** → scopes:
   - `chat:write`
   - `chat:write.public`
   - `commands`
   - `views:read`, `views:write` (cho modal Edit & Approve)
3. Install vào workspace → copy `xoxb-...` token vào Windmill Variable
   `SLACK_BOT_TOKEN`.
4. **Interactivity & Shortcuts** → Request URL =
   `https://windmill.example.com/api/w/main/jobs/run/p/u/<user>/slack-callback`
5. Copy **Signing Secret** → Windmill Variable `SLACK_SIGNING_SECRET`.

### 6.2 Flow `intake-to-cycle` trong Windmill

Trong Windmill UI → **Flows → New** → import script step-by-step theo sơ đồ
`plans/05-phase2-orchestration.md`. Các step chính:

| Step | Mục đích                                                                |
| ---- | ----------------------------------------------------------------------- |
| 1    | Verify `X-Plane-Token` khớp `PLANE_WEBHOOK_SECRET`                      |
| 2    | POST `/readiness` → branch theo `ready` và `size`                       |
| 3    | (suspend) chờ webhook "moved to cycle"                                  |
| 4    | POST `/breakdown` → lưu `draft_id`                                      |
| 5    | Slack `chat.postMessage` + buttons → suspend                            |
| 6    | Resume → loop tasks, gọi Plane API tạo sub-issue                        |
| 7    | Move parent issue → `Todo`                                              |
| 8    | POST `/feedback` với `approved`                                         |

> Mọi gọi Plane API dùng header `X-API-Key: ${PLANE_API_TOKEN}`. Endpoint:
> `${PLANE_BASE_URL}/api/v1/workspaces/${PLANE_WORKSPACE_SLUG}/projects/${PLANE_PROJECT_ID}/issues/`

### 6.3 Cron jobs (control rules)

Trong Windmill → **Schedules** → tạo 4 cron:

| Cron        | Schedule       | Việc                                              |
| ----------- | -------------- | ------------------------------------------------- |
| daily-digest| `0 9 * * *`    | Tổng hợp WIP, blocker top 3, stale count → Slack  |
| aging-check | `0 */2 * * *`  | In-progress > 1.5 ngày không đổi state            |
| stale-check | `0 10 * * *`   | Issue không update > 2 ngày                       |
| wip-check   | hourly         | Assignee có > 2 in-progress → flag               |

### 6.4 Bật webhook Plane

Vào Plane (§2.5.5) → tạo webhook event `issue.created` + `issue.updated` →
trỏ vào Windmill webhook URL (đã copy ở §3.5).

---

## 7. Kiểm thử end-to-end

Một story đi hết vòng để confirm cả 4 service nối đúng.

1. **Tạo issue trong Plane** với label `intake`, body well-formed.
2. **Quan sát Windmill** → flow chạy đến node "wait for cycle".
3. **Kéo issue vào cycle** → flow tiếp tục, gọi `/breakdown`, đăng Slack.
4. **Bấm Approve trên Slack** → flow resume → sub-issue xuất hiện dưới parent.
5. **Verify trong service**:
   ```bash
   docker exec breakdown-svc cat /data/drafts.jsonl | tail -1 | jq .
   docker exec breakdown-svc cat /data/approved.jsonl | tail -1 | jq .
   ```
6. **Verify Metabase** → dashboard có thêm 1 issue.

Nếu cả 6 bước OK → Phase 2 done.

---

## 8. Vận hành thường ngày

### 8.1 Backup (chạy daily)

```bash
#!/usr/bin/env bash
set -euo pipefail
BAK=$REPO/backups
DAY=$(date +%F)
mkdir -p "$BAK"

docker exec plane-db    pg_dump -U plane     plane     | gzip > "$BAK/plane-$DAY.sql.gz"
docker exec db          pg_dump -U postgres  windmill  | gzip > "$BAK/windmill-$DAY.sql.gz"
docker exec metabase_db pg_dump -U metabase  metabase  | gzip > "$BAK/metabase-$DAY.sql.gz"
tar czf "$BAK/zenloom-data-$DAY.tar.gz" -C $REPO data backups

# retention: 14 ngày
find "$BAK" -name "*.gz" -mtime +14 -delete
```

> Cho vào cron host (`crontab -e`): `15 3 * * * /opt/zenloom/scripts/backup.sh`.

### 8.2 Log

Tất cả service dùng Docker `json-file` driver, rotate sẵn (xem
`x-logging` trong các compose). Truy vấn nhanh:

```bash
docker compose logs --tail=200 breakdown-service | jq -c .
docker compose -f docker/windmil.yml --env-file docker/.env logs --tail=200 windmill_server
```

### 8.3 Health check tổng

```bash
curl -fsS http://localhost:8080/api/health/      && echo "plane ok"
curl -fsS http://localhost:8000/api/version       && echo "windmill ok"
curl -fsS http://localhost:3000/api/health        && echo "metabase ok"
curl -fsS http://localhost:8081/health            && echo "breakdown ok"
```

### 8.4 Feedback ritual (1–2 tuần/lần)

```bash
go run ./cmd/diffdrafts --dir ./data | less
```

> Tool này có ở Phase 3 (`plans/06-phase3-metrics.md`). Mỗi pattern leader hay
> sửa → cập nhật `internal/prompt/prompt.go` → re-run Phase 0 5-story
> regression set.

### 8.5 Upgrade Plane (nguy hiểm nhất)

Quy trình bắt buộc:

1. Backup PG + volume (§8.1).
2. Đọc release notes của tag mới — soi schema migration.
3. Pin tag mới trong `plane.env`:
   ```env
   APP_RELEASE=v1.4.0
   ```
4. `docker compose --env-file plane.env pull`
5. `docker compose --env-file plane.env up -d`
6. Theo dõi `migrator` exit 0 → `api healthy`.
7. Smoke test §2.6.
8. Nếu lỗi → rollback: down stack, restore từ dump, pin lại tag cũ.

### 8.6 Restart từng service

```bash
# breakdown-service
docker compose restart breakdown-service

# Plane
cd docker/plane/plane-app
docker compose --env-file plane.env restart api worker

# Windmill
cd docker
docker compose -f windmil.yml --env-file .env restart windmill_server windmill_worker

# Metabase
docker compose -f metabase.yml --env-file .env restart metabase
```

---

## 9. Troubleshooting

| Triệu chứng                                | Nguyên nhân khả dĩ                                | Cách check                                                      |
| ------------------------------------------ | ------------------------------------------------- | --------------------------------------------------------------- |
| `502 llm 404`                              | Sai tên `MODEL_*`                                  | `curl $LLM_BASE_URL/v1/models` đối chiếu                        |
| `breakdown` trả 400 "invalid body"         | Thiếu field `story`                                | Body phải là `{"story":"..."}` không escape JSON                |
| `breakdown` retry rồi vẫn 502              | Model trả prose, không phải JSON                   | Đọc raw log; siết prompt "JSON only" mạnh hơn                   |
| Windmill flow stuck ở suspend              | Slack callback URL sai / signing secret sai        | Kiểm Slack app Interactivity URL, log Windmill                  |
| Plane webhook không tới Windmill           | `WEBHOOK_ALLOWED_HOSTS` thiếu host Windmill        | Set thêm hostname trong `plane.env` → restart `api`             |
| Metabase không thấy bảng                   | `metabase_ro` thiếu GRANT trên schema mới          | Rerun §4.3 (idempotent)                                         |
| Sub-issue đôi (duplicate)                  | Flow Windmill chạy 2 lần / không idempotent        | Trước khi create, list children với label `ai-draft`            |
| `drafts.jsonl` không append                | Volume `./data` không mount / sai permission       | `ls -la data/`; xem owner UID                                   |
| Container không thấy nhau qua DNS          | Không cùng network `zenloom-net`                   | `docker network inspect zenloom-net` xem container list         |

---

## 10. Checklist nhanh (in ra dán tường)

### Setup

- [ ] `docker network create zenloom-net`
- [ ] Plane up + states/labels/cycles configured
- [ ] Plane API token tạo và lưu
- [ ] Windmill up + workspace `main` tạo
- [ ] Windmill Variables điền đủ
- [ ] Metabase up + DB Plane connect qua user RO
- [ ] Dashboard 5 panel tạo (không slice cá nhân)
- [ ] breakdown-service up, `/health` OK
- [ ] Slack app + bot token + signing secret

### End-to-end

- [ ] Story `intake` → flow chạy đến "wait cycle"
- [ ] Kéo vào cycle → Slack draft xuất hiện
- [ ] Approve → sub-issue xuất hiện trong Plane
- [ ] `drafts.jsonl` + `approved.jsonl` có entry pair
- [ ] Dashboard Metabase show issue mới

### Daily

- [ ] Cron backup chạy
- [ ] Daily digest đến Slack lúc 9h
- [ ] Cron aging/stale/wip không lỗi

### Định kỳ (1–2 tuần)

- [ ] Diff `drafts.jsonl` vs `approved.jsonl`
- [ ] Cập nhật prompt nếu có pattern lặp lại
- [ ] Re-run Phase 0 5-story regression set

---

## 11. Tham chiếu

- Triết lý & design rules: [`DECISIONS.md`](./DECISIONS.md)
- Tech spec: [`SPEC.md`](./SPEC.md)
- Roadmap theo phase: [`PLAN.md`](./PLAN.md) + [`plans/`](./plans)
- API contract chi tiết: [`README.md`](./README.md)
- Phase 0 prompt validation: [`plans/02-phase0-validate.md`](./plans/02-phase0-validate.md)
- Phase 2 flow chi tiết: [`plans/05-phase2-orchestration.md`](./plans/05-phase2-orchestration.md)
- Phase 3 metrics: [`plans/06-phase3-metrics.md`](./plans/06-phase3-metrics.md)
- Phase 4 hardening + adoption: [`plans/07-phase4-hardening.md`](./plans/07-phase4-hardening.md)
- Rủi ro & exit criteria: [`plans/08-risks-and-checklists.md`](./plans/08-risks-and-checklists.md)
