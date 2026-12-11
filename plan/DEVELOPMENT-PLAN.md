# Development Plan — Drift Planner API (Golang + PostgreSQL)

Referensi utama: [PRD-backend-go-postgres.md](./PRD-backend-go-postgres.md)

## 1. Arsitektur & Stack yang Direkomendasikan
- **Language:** Go 1.22+
- **HTTP Router & Middleware:** `go-chi/chi/v5` (atau `net/http` Go 1.22+) + `rs/cors` (mengizinkan origin `http://localhost:3000`)
- **Database Driver:** `jackc/pgx/v5` (`pgxpool`) — mendukung tipe native PostgreSQL seperti `BIGINT[]`, `DATE`, `TIMESTAMPTZ`, dan query `COUNT(*) FILTER (WHERE ...)`
- **Database Migration:** `golang-migrate` (atau `goose`)
- **Testing:** Go `testing`, `net/http/httptest`, dan database PostgreSQL khusus test

### Struktur Direktori Target
```text
drift-planner-api/
├── cmd/
│   ├── api/main.go
│   └── migrate/main.go
├── internal/
│   ├── config/          # Load env (PORT, DB_DSN, APP_TIMEZONE, CORS_ORIGIN)
│   ├── db/              # pgxpool connection & health ping
│   ├── timeutil/        # Helper Asia/Jakarta (UTC+7), week/month/quarter boundaries
│   ├── domain/          # Structs, enums, validation, status-timestamp rules
│   ├── repository/      # Query PostgreSQL per modul
│   ├── service/         # Business logic (tasks, daily plan, randomizer, board, reports)
│   └── http/
│       ├── handler/     # HTTP handlers & request/response DTO
│       ├── middleware/  # CORS, request logger, recoverer
│       └── response/    # JSON response & error envelope helpers
├── migrations/
│   ├── 001_init_schema.up.sql
│   ├── 001_init_schema.down.sql
│   └── embed.go
├── plan/
│   ├── PRD-backend-go-postgres.md
│   └── DEVELOPMENT-PLAN.md
├── .env.example
├── .gitignore
├── go.mod
└── README.md
```

---

## 2. Fase Implementasi

### [x] Phase 1: Project Bootstrap, Config & Database Foundation *(Completed)*
**Target:** Server HTTP dapat berjalan, terhubung ke PostgreSQL `routine_planner`, migrasi schema selesai, dan `GET /health` merespons normal.

1. **Inisialisasi Go Module & Config:**
   - [x] `go mod init` dan setup `.env.example` (`PORT=8080`, `DB_DSN=postgres://...`, `APP_TIMEZONE=Asia/Jakarta`, `CORS_ORIGIN=http://localhost:3000`).
   - [x] Loader konfigurasi di `internal/config`.
2. **Timezone & Period Helpers (`internal/timeutil`):**
   - [x] Load lokasi `Asia/Jakarta` (`UTC+7`) secara konsisten (termasuk `time/tzdata` embedded untuk Windows).
   - [x] Helper kalkulasi tanggal `YYYY-MM-DD`: `Today()`, `StartOfWeek()` (Senin), `StartOfMonth()`, `StartOfQuarter()` (`Q1`–`Q4`), serta formatter label (`YYYY-Www`, `YYYY-MM`, `YYYY-Qq`) beserta unit tests.
3. **Database Migrations (`migrations/001_init_schema.up.sql` & `.down.sql`):**
   - [x] Membuat tabel `tasks`, `task_executions`, `randomizer_logs`, beserta seluruh constraint `CHECK`, `UNIQUE (task_id, execution_date)`, dan index dari PRD Bagian 3.
   - [x] Runner migrasi embedded di `cmd/migrate/main.go` (`go run ./cmd/migrate up|down`).
4. **HTTP Server, Middleware & Health Check:**
   - [x] Setup CORS (`http://localhost:3000`), JSON error/response envelope, logging, dan panic recovery.
   - [x] `GET /health` untuk mengecek status API dan koneksi PostgreSQL (`pgxpool.Ping`) beserta unit tests.

**Deliverable Phase 1:** `go build ./...` sukses, migrasi `up` berhasil diterapkan ke PostgreSQL, dan `GET /health` mengembalikan `200 OK` (`status: ok`, `database: ok`, `timezone: Asia/Jakarta`).

---

### [ ] Phase 2: Master Tasks CRUD (`/api/v1/tasks`)
**Target:** Pengelolaan master tugas lengkap dengan validasi enum/range, filter, sorting, dan aturan transisi status.

1. **Domain Model & Validasi:**
   - Validasi `type` (`daily | weekly | monthly | quarterly | one_time`), `category` (`Health | Learning | Works | Home | Games`), `status` (`open | pending | done | dropped`), `source` (`planned | randomized | manual`), `weight` (`1..10`), `cooldown_days` (`>= 0`).
   - Implementasi helper transisi status & timestamp (PRD §4.2):
     - `done` → isi `completed_at = NOW()` (jika nil) dan kosongkan `dropped_at`
     - `dropped` → isi `dropped_at = NOW()` (jika nil)
     - `open` / `pending` → kosongkan `completed_at` dan `dropped_at`
2. **Endpoints:**
   - `GET /api/v1/tasks` — filter `type`, `category`, `status`, `is_randomizable`, `is_active`, `q` (search judul), serta sorting dengan whitelist (`sort_by`: `created_at | weight | scheduled_date | due_date | title`, `order`: `asc | desc`).
   - `POST /api/v1/tasks` — buat tugas baru.
   - `GET /api/v1/tasks/{id}` — detail tugas.
   - `PATCH /api/v1/tasks/{id}` — partial update atribut & status.
   - `DELETE /api/v1/tasks/{id}` — hard-delete jika `type = 'one_time'` dan belum memiliki baris di `task_executions`; selain itu lakukan soft-archive (`is_active = false`).

---

### [ ] Phase 3: Daily Plan, Executions & Weighted Randomizer
**Target:** Rencana harian, pencatatan eksekusi per tanggal, dan randomizer berbobot dengan aturan cooldown & batas reroll.

1. **Daily Plan & Execution Endpoints:**
   - `GET /api/v1/plan/daily?date=YYYY-MM-DD`
     - Mengambil `task_executions` + data `tasks` pada `date`.
     - Menghitung ringkasan progres harian (`total`, `done`, `pending`, `open`, `dropped`, `completion_rate`).
     - Mengembalikan `has_plan`, sisa kuota `reroll` dari `randomizer_logs` (`max_reroll - reroll_count`, default `3`), serta daftar tugas `weekly` aktif di minggu yang sama.
   - `POST /api/v1/plan/daily/tasks`
     - Menambahkan tugas manual ke `task_executions` (`source = 'manual'`, `period_type = 'daily'`, `period_start = date`) dengan penanganan konflik `UNIQUE (task_id, execution_date)`.
   - `PATCH /api/v1/executions/{id}/status`
     - Update `status` dan `notes` pada `task_executions` sesuai aturan timestamp PRD §4.2.
2. **Weighted Randomizer (`POST /api/v1/plan/daily/randomize`):**
   - Dijalankan dalam transaksi database:
     1. Jika `is_reroll = true`, cek kuota di `randomizer_logs` untuk `target_date` (tolak jika `reroll_count >= max_reroll`).
     2. Ambil kandidat tugas: `is_active = TRUE`, `is_randomizable = TRUE`, `status != 'dropped'`, serta filter opsional `category`.
     3. Kecualikan tugas yang sudah ada pada `target_date` atau memiliki riwayat eksekusi `done` / `randomized` dalam rentang `cooldown_days` terakhir sebelum `target_date`.
     4. Lakukan *weighted random sampling* tanpa pengulangan berdasarkan `weight`.
     5. Simpan hasil ke `task_executions` (`period_type = 'daily'`, `source = 'randomized'`) dan catat ke `randomizer_logs` (`selected_task_ids`, `reroll_count`).
     6. Jika kandidat kurang dari `count` yang diminta, kembalikan respons yang jelas (daftar parsial + pesan peringatan atau `422`) agar frontend dapat menyarankan penyesuaian di `/tasks`.

---

### [ ] Phase 4: Jira / Drag-and-Drop Board (`/api/v1/board`)
**Target:** Pengelompokan item ke kolom papan waktu dan pemindahan antar kolom.

1. `GET /api/v1/board?anchor_date=YYYY-MM-DD`
   - Mengelompokkan item berdasarkan `anchor_date` (default: hari ini di `Asia/Jakarta`) ke kolom: `open_task`, `today`, `tomorrow`, `in_two_days`, dan `next_week`.
2. `PATCH /api/v1/board/move`
   - Menerima `task_id` / `execution_id`, `target_column`, dan opsional `status`.
   - Memetakan `target_column` ke tanggal:
     - `open_task` → `scheduled_date = NULL`, `status = 'open'`
     - `today` → `today`
     - `tomorrow` → `today + 1 day`
     - `in_two_days` → `today + 2 days`
     - `next_week` → Senin minggu berikutnya
   - Menerapkan aturan status-timestamp jika `status` ikut diubah.

---

### [ ] Phase 5: Reporting & Time-Series Trends (`/api/v1/reports`)
**Target:** Agregasi laporan per periode dan data grafik deret waktu dari `task_executions`.

1. `GET /api/v1/reports/summary?granularity=daily|weekly|monthly|quarterly&anchor_date=YYYY-MM-DD`
   - Menghitung rentang `[start_date, end_date]` dan label periode (`YYYY-MM-DD`, `YYYY-Www`, `YYYY-MM`, `YYYY-Qq`) di `Asia/Jakarta`.
   - Mengagregasi `total_count`, `done_count`, `open_count`, `pending_count`, `dropped_count`, `completion_rate`, breakdown `source` (`planned`, `randomized`, `manual`), serta breakdown per `category`.
2. `GET /api/v1/reports/trend?granularity=weekly|monthly|quarterly&anchor_date=YYYY-MM-DD`
   - Mengembalikan titik deret waktu terurut (harian untuk `weekly`, mingguan untuk `monthly`, bulanan untuk `quarterly`) termasuk bucket bernilai `0` agar siap dirender di grafik.

---

### [ ] Phase 6: Testing, Verification & Documentation
1. **Unit Tests:** Perhitungan batas waktu `Asia/Jakarta` (lintas tahun/kuartal/minggu), aturan status-timestamp, serta logika weighted randomizer + cooldown.
2. **Integration Tests:** Pengujian endpoint HTTP end-to-end terhadap PostgreSQL (CRUD, daily plan & reroll limit, board move, dan agregasi reporting).
3. **Verifikasi CORS & Dokumentasi:** Uji header CORS untuk `http://localhost:3000` dan lengkapi `README.md` dengan panduan setup, env, migrasi, serta contoh request/response API.
