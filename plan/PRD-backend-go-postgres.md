# PRD — Drift Planner API (Golang + PostgreSQL)

## 1. Ringkasan Produk
`drift-planner-api` adalah backend REST API untuk aplikasi **Drift Planner** (Routine & Task Planner). API ini mengelola master tugas (`tasks`), penjadwalan harian/mingguan/bulanan/kuartalan, papan geser antar-waktu (`jira` board), *randomizer* tugas saat rencana harian kosong, serta agregasi laporan (`daily`, `weekly`, `monthly`, `quarterly`).

## 2. Stack & Lingkungan
- **Language:** Golang
- **Database:** PostgreSQL (`routine_planner` di `localhost:5432`, timezone aplikasi `Asia/Jakarta` / `UTC+7`)
- **Format Pertukaran Data:** JSON (`Content-Type: application/json`)
- **CORS:** Izinkan origin `http://localhost:3000` (Next.js frontend)

## 3. Model Data PostgreSQL (`SQL Schema`)

### 3.1 Enum / Nilai Validasi
- `type`: `daily` | `weekly` | `monthly` | `quarterly` | `one_time`
- `category`: `Health` | `Learning` | `Works` | `Home` | `Games`
- `status`: `open` | `pending` | `done` | `dropped`
- `source`: `planned` | `randomized` | `manual`

### 3.2 Tabel `tasks`
Menyimpan definisi maupun item tugas (baik berulang maupun satu kali / *one_time*).

```sql
CREATE TABLE IF NOT EXISTS tasks (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(180) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    type VARCHAR(20) NOT NULL CHECK (type IN ('daily', 'weekly', 'monthly', 'quarterly', 'one_time')),
    category VARCHAR(30) NOT NULL CHECK (category IN ('Health', 'Learning', 'Works', 'Home', 'Games')),
    status VARCHAR(20) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'pending', 'done', 'dropped')),
    source VARCHAR(20) NOT NULL DEFAULT 'manual' CHECK (source IN ('planned', 'randomized', 'manual')),
    scheduled_date DATE NULL,
    due_date DATE NULL,
    is_recurring BOOLEAN NOT NULL DEFAULT FALSE,
    weight INT NOT NULL DEFAULT 1 CHECK (weight >= 1 AND weight <= 10),
    cooldown_days INT NOT NULL DEFAULT 1 CHECK (cooldown_days >= 0),
    is_randomizable BOOLEAN NOT NULL DEFAULT TRUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    completed_at TIMESTAMPTZ NULL,
    dropped_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_date ON tasks (scheduled_date);
CREATE INDEX IF NOT EXISTS idx_tasks_status_type ON tasks (status, type);
CREATE INDEX IF NOT EXISTS idx_tasks_category ON tasks (category);
CREATE INDEX IF NOT EXISTS idx_tasks_randomizer ON tasks (is_active, is_randomizable, status);
```

### 3.3 Tabel `task_executions`
Menyimpan riwayat eksekusi per tanggal/periode agar tugas berulang (`daily`, `weekly`, `monthly`, `quarterly`) memiliki histori harian/mingguan/bulanan/kuartalan yang akurat tanpa menimpa definisi dasarnya.

```sql
CREATE TABLE IF NOT EXISTS task_executions (
    id BIGSERIAL PRIMARY KEY,
    task_id BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    execution_date DATE NOT NULL,
    period_type VARCHAR(20) NOT NULL CHECK (period_type IN ('daily', 'weekly', 'monthly', 'quarterly')),
    period_start DATE NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'pending', 'done', 'dropped')),
    source VARCHAR(20) NOT NULL DEFAULT 'planned' CHECK (source IN ('planned', 'randomized', 'manual')),
    completed_at TIMESTAMPTZ NULL,
    dropped_at TIMESTAMPTZ NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (task_id, execution_date)
);

CREATE INDEX IF NOT EXISTS idx_exec_date_status ON task_executions (execution_date, status);
CREATE INDEX IF NOT EXISTS idx_exec_period ON task_executions (period_type, period_start, status);
```

### 3.4 Tabel `randomizer_logs`
Mencatat sesi *randomizer* dan jumlah *reroll* per tanggal.

```sql
CREATE TABLE IF NOT EXISTS randomizer_logs (
    id BIGSERIAL PRIMARY KEY,
    target_date DATE NOT NULL,
    reroll_count INT NOT NULL DEFAULT 0,
    max_reroll INT NOT NULL DEFAULT 3,
    selected_task_ids BIGINT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_randomizer_target_date ON randomizer_logs (target_date);
```

## 4. Aturan Bisnis Utama
1. **Timezone Konsisten:** Semua perhitungan tanggal (`YYYY-MM-DD`), awal minggu (Senin), awal bulan, dan awal kuartal (`Q1`: Jan–Mar, `Q2`: Apr–Jun, `Q3`: Jul–Sep, `Q4`: Okt–Des) memakai zona waktu `Asia/Jakarta` (`UTC+7`).
2. **Status & Timestamp:**
   - Jika `status` diubah menjadi `done`, isi `completed_at = NOW()` (jika belum terisi) dan kosongkan `dropped_at`.
   - Jika `status` diubah menjadi `dropped`, isi `dropped_at = NOW()` (jika belum terisi).
   - Jika dikembalikan ke `open` atau `pending`, kosongkan `completed_at` dan `dropped_at`.
3. **Logika Randomizer (`POST /api/v1/plan/daily/randomize`):**
   - Dipakai saat rencana untuk `target_date` belum ada atau saat pengguna melakukan *reroll* (maksimal `max_reroll`, default `3`).
   - Ambil kandidat tugas yang `is_active = TRUE`, `is_randomizable = TRUE`, dan `status != 'dropped'`.
   - Kecualikan tugas yang sudah muncul pada `target_date` atau memiliki riwayat eksekusi `done`/`randomized` dalam rentang `cooldown_days` terakhir sebelum `target_date`.
   - Lakukan pemilihan berbobot (*weighted random*) berdasarkan `weight`.
   - Simpan hasil ke `task_executions` (`execution_date = target_date`, `period_type = 'daily'`, `source = 'randomized'`).
   - Jika kandidat tidak mencukupi setelah filter *cooldown*, kembalikan respons yang jelas (misal `422` atau `200` dengan daftar parsial + pesan peringatan) agar UI bisa menyarankan penyesuaian di `/tasks`.
4. **Board / Jira Move (`PATCH /api/v1/board/move`):**
   - Mendukung pemindahan tugas antar kolom:
     - `open_task` -> `scheduled_date = NULL`, `status = 'open'`
     - `today` -> `scheduled_date = today`
     - `tomorrow` -> `scheduled_date = today + 1 day`
     - `in_two_days` -> `scheduled_date = today + 2 days`
     - `next_week` -> `scheduled_date = next Monday`

## 5. Kontrak Endpoint API (`Base Path: /api/v1`)

### Health & Tasks
- `GET /health` — Cek status API & koneksi DB.
- `GET /api/v1/tasks` — List tugas dengan filter query: `type`, `category`, `status`, `is_randomizable`, `is_active`, `q` (search judul), serta sorting: `sort_by` (`created_at`, `weight`, `scheduled_date`, `due_date`, `title`) dan `order` (`asc` | `desc`).
- `POST /api/v1/tasks` — Buat tugas baru.
- `GET /api/v1/tasks/{id}` — Detail tugas.
- `PATCH /api/v1/tasks/{id}` — Update atribut tugas atau `status`.
- `DELETE /api/v1/tasks/{id}` — Soft archive (`is_active = false`) atau hapus tugas `one_time` yang belum punya histori.

### Daily Plan & Randomizer
- `GET /api/v1/plan/daily?date=YYYY-MM-DD` — Mengambil daftar eksekusi/tugas untuk tanggal tertentu, ringkasan progres harian, status `has_plan`, sisa kuota `reroll`, serta ringkasan tugas `weekly` aktif di minggu yang sama.
- `POST /api/v1/plan/daily/tasks` — Menambahkan tugas manual ke rencana tanggal tertentu.
- `POST /api/v1/plan/daily/randomize` — Menjalankan *randomizer* atau *reroll* untuk `date` (`count`, `category`, `is_reroll`).
- `PATCH /api/v1/executions/{id}/status` — Mengubah `status` (`open` | `pending` | `done` | `dropped`) dan `notes`.

### Jira / Drag-and-Drop Board
- `GET /api/v1/board?anchor_date=YYYY-MM-DD` — Mengembalikan item yang dikelompokkan ke kolom `open_task`, `today`, `tomorrow`, `in_two_days`, dan `next_week`.
- `PATCH /api/v1/board/move` — Memindahkan item (`task_id` / `execution_id`) ke `target_column` (`open_task` | `today` | `tomorrow` | `in_two_days` | `next_week`) dan/atau mengubah `status`.

### Reporting
- `GET /api/v1/reports/summary?granularity=daily|weekly|monthly|quarterly&anchor_date=YYYY-MM-DD`
  - Mengembalikan rentang tanggal periode, label (`YYYY-MM-DD`, `YYYY-Www`, `YYYY-MM`, `YYYY-Qq`), total item, jumlah `done`, `open`, `pending`, `dropped`, `completion_rate`, breakdown `source` (`planned` vs `randomized` vs `manual`), dan breakdown per `category` (`Health`, `Learning`, `Works`, `Home`, `Games`).
- `GET /api/v1/reports/trend?granularity=weekly|monthly|quarterly&anchor_date=YYYY-MM-DD`
  - Mengembalikan titik deret waktu (*time-series*) untuk grafik (harian dalam *weekly*, mingguan dalam *monthly*, bulanan dalam *quarterly*).

## 6. Query SQL Referensi untuk Reporting
Gunakan `task_executions` sebagai sumber utama histori periode:

```sql
-- Contoh ringkasan berdasarkan rentang tanggal [start_date, end_date]
SELECT
    COUNT(*) AS total_count,
    COUNT(*) FILTER (WHERE status = 'done') AS done_count,
    COUNT(*) FILTER (WHERE status = 'pending') AS pending_count,
    COUNT(*) FILTER (WHERE status = 'open') AS open_count,
    COUNT(*) FILTER (WHERE status = 'dropped') AS dropped_count,
    ROUND(
        CASE WHEN COUNT(*) = 0 THEN 0
        ELSE (COUNT(*) FILTER (WHERE status = 'done')::NUMERIC / COUNT(*)::NUMERIC) * 100
        END, 2
    ) AS completion_rate
FROM task_executions
WHERE execution_date BETWEEN $1 AND $2;
```