# SIAKAD Program Studi Kedokteran (`siakad_kedokteran`)

Sistem Informasi Akademik Program Studi Kedokteran berbasis **Go (Clean Architecture)**, **PostgreSQL 16**, dan **React + TypeScript (Vite + TanStack Query)**. Mencakup **Level 1 hingga Level 3** serta **Level 4 Jalur A (Penjadwalan Rotasi Koas)**.

---

## 1. Cara Menjalankan Aplikasi (Satu Perintah)

### Prasyarat
- **Docker** & **Docker Compose** (`Docker Desktop` dalam kondisi aktif).

### Langkah Menjalankan
1. Salin template environment variables:
   ```powershell
   Copy-Item .env.example .env
   ```
   *(Jika port PostgreSQL `5432` di mesin host sudah terpakai service lokal, ubah `POSTGRES_PORT=5433` di `.env` — koneksi antar container di Docker tetap menggunakan port internal `5432`).*
2. Jalankan seluruh stack (`db`, `db-init` migrasi & seed otomatis, `backend`, `frontend`):
   ```powershell
   docker compose up --build
   ```
   *(Tambahkan `-d` jika ingin berjalan di background).*
3. Akses aplikasi:
   - **Frontend Web UI:** `http://localhost:5173`
   - **Backend REST API:** `http://localhost:8080/api/v1/health`

---

## 2. Pengujian (Automated Tests & Manual Testing)

### A. Unit Test Go (`handler` & `service`)
```powershell
cd backend
go test -v ./...
```

### B. Full Test Suite dengan Race Detector + Integration Test PostgreSQL
Pastikan container `db` (`siakad_db`) dan `db-init` sudah berjalan, lalu jalankan via Docker `golang:1.23-alpine` (atau lokal dengan `gcc` & Go):
```powershell
docker run --rm --network siakad-fullstack_default `
  -e CGO_ENABLED=1 `
  -e TEST_DATABASE_URL="postgres://siakad:siakad_dev_password_change_me@db:5432/siakad_kedokteran?sslmode=disable" `
  -v "${PWD}\backend:/app" -w /app golang:1.23-alpine `
  sh -c "apk add --no-cache gcc musl-dev >/dev/null && go test -v -race ./..."
```

### C. Type-Check & Build Frontend (React + TypeScript Strict)
```powershell
cd frontend
npm install
npm run build
```

### D. Ringkasan Cakupan Automated Testing
Seluruh skenario berikut berjalan secara otomatis melalui perintah *automated test* (`go test` dan `npm run build`) di atas:
- **Automated Unit Test Backend Go (29 test case):**
  - **Level 1 (3 case):** validasi total bobot `100%`, ambang batas `OSCE >= 70`, dan deteksi siklus prasyarat blok ([blok_service_test.go](./backend/internal/service/blok_service_test.go)).
  - **Level 2 (17 case + 1 cek dosen pengampu):** autentikasi `bcrypt`/JWT/hash SHA-256 refresh token & rotasi ([auth_service_test.go](./backend/internal/service/auth_service_test.go)), RBAC 3 role & kepemilikan data ([rbac_test.go](./backend/internal/handler/rbac_test.go)), serta 11 skenario aturan KRS Blok — status `cuti`/`lulus`/`dropout`, batas tepat/lebih `24` SKS, prasyarat, dan ambil ulang `TIDAK_LULUS` ([krs_service_test.go](./backend/internal/service/krs_service_test.go)).
  - **Level 3 (5 case):** pembatasan dosen pengampu blok (`403`), kelulusan wajib komponen/OSCE, batas nilai remedial `70`, lock & `ADMIN_OVERRIDE` + `audit_log_nilai`, *optimistic locking* (`409 Conflict`), dan kalkulasi IPS/IPK ([nilai_transkrip_test.go](./backend/internal/service/nilai_transkrip_test.go)).
  - **Level 4A (4 case):** solver penjadwalan rotasi koas bebas konflik dan penolakan `422` untuk kuota/periode *infeasible* ([koas_service_test.go](./backend/internal/service/koas_service_test.go)).
- **Automated Integration Test PostgreSQL (1 skenario E2E):** uji HTTP router + DB nyata untuk alur login/refresh rotation, pagination/search, KRS prasyarat, input nilai + remedial, audit log, dan transkrip ([api_integration_test.go](./backend/internal/integration/api_integration_test.go)).
- **Automated Frontend Build & Type-Check:** verifikasi tipe TypeScript strict dan bundling produksi (`tsc -b && vite build`).

### E. Manual Testing (Smoke Test End-to-End UI)
Untuk melengkapi *automated test* di atas — khususnya memverifikasi alur interaksi browser, *route guard*, pencarian/filter lintas-role, *scroll* layout, tampilan matriks koas, serta unduhan file **CSV & PDF** — pengujian manual juga dijalankan di `http://localhost:5173` (setelah `docker compose up --build`) mengikuti **23 skenario (`MT-01`–`MT-23`)** di [docs/MANUAL-TESTING.md](./docs/MANUAL-TESTING.md):
- **Autentikasi & RBAC (`MT-01`–`MT-04`):** validasi gagal login, menu sidebar sesuai role, *route guard* browser, dan logout.
- **Master Data & KRS Blok (`MT-05`–`MT-12`):** pencarian/filter, validasi NIM/bobot `100%`/siklus prasyarat, prasyarat `BLK-2.1`, dan penolakan mahasiswa `cuti`.
- **Penilaian, Audit Log, & Transkrip (`MT-13`–`MT-20`):** batas dosen pengampu, `OSCE < 70` $\rightarrow$ `Tidak Lulus`, remedial cap `70.00`, kunci nilai, `Admin Override`, audit log, serta unduhan **Ekspor CSV** dan **Ekspor PDF**.
- **Rotasi Koas (`MT-21`–`MT-23`):** generate jadwal angkatan `2022`, uji skenario *infeasible* (`422` + rollback penuh), dan tampilan jadwal akun mahasiswa koas.

### F. Batasan Pengujian & Pernyataan Transparansi
- **Batasan Cakupan Saat Ini:**
  - Unit test Go (`29` case) berjalan menggunakan *mock/fake repository* (tanpa koneksi DB/jaringan nyata), sedangkan integration test PostgreSQL hanya aktif bila `TEST_DATABASE_URL` diisi (otomatis `SKIP` jika dijalankan tanpa DB uji).
  - Frontend baru diverifikasi melalui *type-check* & bundling (`tsc -b && vite build`) tanpa *automated UI/E2E runner* (Vitest/Playwright); perilaku browser, scroll layout, dan file unduhan CSV/PDF diverifikasi manual melalui [docs/MANUAL-TESTING.md](./docs/MANUAL-TESTING.md).
  - Uji beban (*load testing*) belum disertakan (termasuk rencana Level 4 Jalur B).
- **Catatan Kejujuran & Uji Lanjutan yang Dibutuhkan:**
  Rangkaian automated test dan *smoke test* manual di atas memvalidasi skenario utama dan *edge case* yang diidentifikasi selama pengembangan, **namun tidak menjamin sistem sepenuhnya bebas dari bug**. Sebelum digunakan di lingkungan produksi nyata, tetap diperlukan pengujian lebih rinci meliputi: (1) *automated UI E2E & cross-device/responsive testing*, (2) cakupan *integration test* negatif & *concurrency race* di level HTTP untuk seluruh endpoint, serta (3) *load/stress testing* (`k6`/`hey`) dan audit keamanan mendalam.

---

## 3. Daftar Akun Demo (Data Seed)

Seluruh akun demo dari [001_seed_data.sql](./backend/seed/001_seed_data.sql) menggunakan kata sandi default: **`Password123!`**

| Role | Email | Password | Profil Terkait |
| :--- | :--- | :--- | :--- |
| `admin_akademik` | `admin@fk.dinus.ac.id` | `Password123!` | Administrator Akademik |
| `dosen` | `dosen.fk@fk.dinus.ac.id` | `Password123!` | dr. Hendra Wijaya, Sp.PD (`198005152005011001`) |
| `mahasiswa` | `mahasiswa1@mhs.dinus.ac.id` | `Password123!` | Nadia Kusuma Putri (`A12.2024.00001`, Angkatan 2024) |
| `mahasiswa` | `koas1@mhs.dinus.ac.id` | `Password123!` | Arif Rahman Hakim (`A12.2022.00001`, Angkatan 2022 — Koas) |

---

## 4. Cakupan Level & Fitur

### Diselesaikan (Level 1 – Level 3 & Level 4 Jalur A)
- **Level 1 — Fondasi & Master Data:** CRUD `Mahasiswa` (regex NIM, filter/search/pagination), `Dosen`, `TahunAkademik`, dan `Blok` + `blok_komponen` (total bobot atomik = `100.00%`, `OSCE >= 70.00`) + `blok_prasyarat` (pencegahan siklus DFS).
- **Level 2 — Autentikasi, RBAC, & KRS Blok:** Login/Refresh/Logout JWT + rotasi token hash **SHA-256** (`refresh_tokens`), password hashing `bcrypt`, middleware RBAC & pembatasan kepemilikan data backend, penugasan `blok_dosen`, serta registrasi KRS Blok transaksional (`aktif`, prasyarat `LULUS`, batas `24` SKS, ambil ulang hanya `TIDAK_LULUS`).
- **Level 3 — Penilaian Multi-Komponen, Remedial, Audit Log, & Transkrip:** Input nilai `MCQ`/`PBL`/`Skills_Lab`/`OSCE` dengan *optimistic locking* (`version`), kalkulasi kelulusan wajib (`nilai_akhir >= 60` **dan** semua komponen wajib lulus termasuk `OSCE >= 70`), remedial maksimal 1x (`nilai_efektif = min(nilai_remedial, 70)`), kunci nilai & `ADMIN_OVERRIDE` wajib `alasan` + `audit_log_nilai` append-only transaksional, serta transkrip IPS/IPK berbobot SKS dan ekspor **CSV & PDF**.
- **Level 4 Jalur A — Penjadwalan Rotasi Koas:** CRUD master `RumahSakit`, `DepartemenKlinik`, `PeriodeRotasi`, dan `KapasitasRotasi`, serta generator jadwal otomatis satu angkatan ([koas_service.go](./backend/internal/service/koas_service.go), detail di [docs/ARSITEKTUR.md](./docs/ARSITEKTUR.md#6-algoritma-penjadwalan-rotasi-koas-level-4-jalur-a)):
  - **Algoritma (*Backtracking CSP*):** Setiap pasangan *(mahasiswa aktif, departemen wajib)* dipetakan ke slot `(periode, rumah_sakit)`. Setelah cek awal kecukupan periode non-overlap dan total kuota departemen, solver memprioritaskan pasangan dengan pilihan paling sedikit (**MRV** + *forward checking* agar cabang buntu langsung dipangkas) lalu memilih slot berkuota terbesar lebih dulu (**LCV**).
  - **Kompleksitas:** Waktu *worst-case* $O((P \times R)^{M \times D})$ dengan batas pengaman `250.000` iterasi (selesai dalam milidetik pada skala angkatan nyata berkat pemangkasan MRV/kuota); memori $O(M \times D + D \times R \times P + P^2)$.
  - **Jika Tidak Ada Solusi (*Infeasible*):** Eksekusi berjalan dalam satu transaksi PostgreSQL (`defer tx.Rollback()`) sebelum mengubah tabel jadwal; bila tidak ada solusi, **jadwal lama tidak berubah (rollback penuh)** dan API mengembalikan **HTTP `422 Unprocessable Entity`** dengan pesan penyebab spesifik (kuota kurang, periode kurang/tumpang tindih, atau kombinasi constraint buntu).

### Fitur yang Sengaja Tidak Dikerjakan & Alasannya
1. **Level 4 Jalur B (Skalabilitas dan Operasional):** Sesuai arahan proyek untuk memilih satu jalur fokus di Level 4, implementasi difokuskan penuh pada **Jalur A (Rotasi Koas)**. Fitur khusus Jalur B seperti impor nilai massal CSV 5.000+ baris asinkron (job queue/worker), caching transkrip, rate limiting login, metrik dasar, serta uji beban (`k6`/`hey`) belum dikerjakan agar algoritma CSP, transaksi DB, dan UI Jalur A selesai tuntas — sementara aspek konkurensi *optimistic locking* (`version`) + transaksi DB dan endpoint `/api/v1/health` sudah diterapkan.
2. **Aktivasi Akun Mandiri / Self-Registration (`users` linking UI untuk mahasiswa/dosen baru):** Profil `mahasiswa` dan `dosen` dapat dibuat terpisah (`user_id` nullable), sedangkan akun login demo disiapkan lewat seed. Pembuatan akun otomatis per profil baru belum disertakan agar alur admin tetap sederhana dalam batas waktu tes.

---

## 5. Penanganan Ambiguitas, Asumsi Teknis, & Aturan Bisnis

### Bagaimana Ambiguitas Ditemukan
Seluruh ambiguitas diidentifikasi sejak **Fase 1 (Pra-Implementasi)** melalui analisis silang (*cross-check*) antara brief, [SPEC.md](./SPEC.md)  yang dicatat pada [docs/REQUIREMENT-ANALYSIS.md](./docs/REQUIREMENT-ANALYSIS.md) — misalnya memeriksa setiap kolom nullable (`user_id`), status boolean (`is_locked`), rumus agregasi nilai/IPK, serta kriteria peserta koas sebelum kode ditulis.

### Daftar Ambiguitas & Asumsi yang Diambil
1. **Skala Bobot IPK (`konversi_nilai`):**
   - *Ambiguitas:* Brief menetapkan batas nilai huruf (`A >= 80`, `B+ >= 75`, `B >= 70`, `C+ >= 65`, `C >= 60`, `D >= 50`, `E < 50`), namun tidak mencantumkan bobot IPK.
   - *Asumsi:* Dipakai skala standar `4.00` perguruan tinggi Indonesia: `A = 4.00`, `B+ = 3.50`, `B = 3.00`, `C+ = 2.50`, `C = 2.00`, `D = 1.00`, `E = 0.00`.
2. **Perhitungan IPS vs IPK & Nilai Huruf Saat Gagal Komponen:**
   - *Ambiguitas:* Spesifikasi tidak merinci apakah blok yang diulang tetap dihitung ganda pada IPK, serta bagaimana nilai huruf disimpan jika rata-rata akhir $\ge 80$ namun gagal komponen wajib (`OSCE < 70`).
   - *Asumsi:* **IPS** dihitung dari seluruh blok final pada semester & tahun akademik terkait, sedangkan **IPK** hanya mengambil `attempt_ke` tertinggi (terakhir) per `blok_id`. Bila gagal komponen wajib, `status` tetap `TIDAK_LULUS` sementara `nilai_akhir` & `nilai_huruf` tetap disimpan sesuai rentang agar transkrip transparan.
3. **Aktivasi Akun Login Mahasiswa & Dosen Baru (`user_id` nullable):**
   - *Ambiguitas:* Pada DBML, kolom `mahasiswa.user_id` dan `dosen.user_id` bersifat nullable, tetapi tidak dirinci apakah pembuatan profil otomatis membuat akun login.
   - *Asumsi:* `admin_akademik` dapat mengelola profil master `mahasiswa`/`dosen` terpisah dari akun `users`, sementara akun login demo tiap role disiapkan melalui data seed ([001_seed_data.sql](./backend/seed/001_seed_data.sql)).
4. **Alur Penguncian Nilai (`krs_blok.is_locked`):**
   - *Ambiguitas:* Tidak dijelaskan mekanisme dan waktu penguncian nilai terhadap perubahan dosen.
   - *Asumsi:* `admin_akademik` mengunci nilai per `krs_blok` via `POST /api/v1/nilai/:krsBlokId/lock`; setelah terkunci, `dosen` ditolak (`403`) dan perubahan hanya diizinkan melalui `ADMIN_OVERRIDE` dengan `alasan` tertulis yang masuk ke `audit_log_nilai`.
5. **Kelayakan Peserta & Metode Penjadwalan Koas (Level 4A):**
   - *Ambiguitas:* Brief tidak menetapkan kriteria mahasiswa yang dijadwalkan ke stase klinik maupun algoritma spesifik generator jadwal.
   - *Asumsi:* Generator rotasi memproses seluruh mahasiswa berstatus `aktif` pada `angkatan` yang dipilih di payload menggunakan **Backtracking CSP (MRV + LCV + Forward Checking)**, dan melakukan rollback penuh (`422`) bila kombinasi kuota/periode tidak *feasible*.

---

## 6. Rencana Pengembangan Tambahan (Roadmap 2 Minggu)

- **Minggu 1 — Implementasi Level 4 Jalur B (Skalabilitas & Asinkron) & Manajemen Akun:**
  - **Impor Nilai Massal Asinkron (CSV 5.000+ baris):** membangun endpoint upload CSV yang diproses oleh *background job queue/worker*, lengkap dengan pelacakan progres (*job status*) dan laporan detail baris yang gagal validasi.
  - **Caching Transkrip & Rate Limiting Login:** menambahkan layer caching (Redis/in-memory dengan *cache invalidation* otomatis saat nilai di-update/remedial/override) pada endpoint transkrip, serta *rate limiting* pada `/api/v1/auth/login` dan `/api/v1/auth/refresh`.
  - **Manajemen Akun Terintegrasi:** aktivasi akun `users` (penautan `user_id` & reset kata sandi sementara) langsung dari halaman Admin Mahasiswa dan Dosen, serta ekspor jadwal rotasi koas (Level 4A) ke PDF/Excel.
  - **Pengayaan Dashboard per Role:** menambahkan statistik status mahasiswa & ringkasan audit/job untuk **Admin**, progres input nilai & kebutuhan remedial per blok untuk **Dosen**, serta kartu IPK, semester aktif dinamis, dan widget jadwal stase koas untuk **Mahasiswa**.
  - **Optimasi Responsive Mobile & Tablet UI:** penyempurnaan antarmuka untuk layar ponsel dan tablet (mengubah tabel matriks penilaian/koas menjadi *card-list* adaptif pada layar `< 640px`, menambahkan *backdrop overlay* pada drawer sidebar, dan menyesuaikan grid form/modal di layar sempit).
- **Minggu 2 — Observabilitas, Uji Beban, & Otomasi Kualitas:**
  - **Structured Logging & Metrik Dasar:** menerapkan *structured JSON logging* (`slog`) di seluruh middleware/handler serta endpoint metrik operasional dasar (throughput, latency p95/p99, error rate, dan pool DB) untuk melengkapi `/api/v1/health`.
  - **Uji Beban (*Load Testing*) & Analisis:** menjalankan pengujian beban dengan `k6` atau `hey` pada endpoint transkrip (perbandingan sebelum vs sesudah caching), login, dan skenario konkurensi *optimistic locking* dua dosen mengubah nilai bersamaan, disertai analisis hasilnya.
  - **Otomasi CI/CD & E2E Browser:** mengotomatiskan 23 skenario smoke test di [docs/MANUAL-TESTING.md](./docs/MANUAL-TESTING.md) dengan **Playwright** dan pipeline **GitHub Actions** (`go test -v -race ./...`, `tsc -b && vite build`, Docker build check).

---

## Dokumentasi Terkait
- [SPEC.md](./SPEC.md) — Spesifikasi teknis & DBML (*Single Source of Truth*)
- [DESIGN.md](./DESIGN.md) — Pedoman UI/UX (identitas visual UDINUS)
- [docs/REQUIREMENT-ANALYSIS.md](./docs/REQUIREMENT-ANALYSIS.md) — Analisis kebutuhan Fase 1, matriks aturan bisnis, & daftar awal ambiguitas
- [docs/ARSITEKTUR.md](./docs/ARSITEKTUR.md) — Arsitektur Go/React, transaksi/locking, & algoritma CSP koas
- [docs/ERD.md](./docs/ERD.md) — Diagram relasi database (18 tabel)
- [docs/API.md](./docs/API.md) — Dokumentasi detail REST API, payload JSON, & kode error
- [docs/MANUAL-TESTING.md](./docs/MANUAL-TESTING.md) — Panduan & checklist *manual smoke testing* end-to-end (UI)
- [docs/AI-USAGE-LOG.md](./docs/AI-USAGE-LOG.md) — Log proses, verifikasi, & refleksi penggunaan AI
