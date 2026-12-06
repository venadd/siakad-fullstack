# AI Usage Log (`siakad_kedokteran`)

Dokumen ini mencatat penggunaan asisten AI dalam perancangan, implementasi, dan verifikasi proyek SIAKAD Program Studi Kedokteran.

---

## Entri #1 — Perancangan Arsitektur Modular Agent Skills & Instruksi Proyek

- **Tanggal:** 2026-12-05
- **Fase:** Inisialisasi Arsitektur & Standar Pengembangan
- **Konteks / Prompt:**
  Membuat sistem modular Agent Skills di `.agent/skills/` berdasarkan `SPEC.md` dan skema DBML `siakad_kedokteran`, memperbarui `AGENTS.md` sebagai rujukan otomatis lintas sesi, serta menyiapkan `docs/AI-USAGE-LOG.md`.
- **Artefak yang Dihasilkan:**
  1. `.agent/skills/medical-domain-rules/SKILL.md` — Aturan bisnis KRS Blok, komponen & remedial (cap 70), kelulusan wajib OSCE >= 70, `audit_log_nilai` transaksional, IPS/IPK, dan rotasi koas (Level 4A).
  2. `.agent/skills/go-clean-backend/SKILL.md` — Standar layer `handler -> service -> repository`, `context.Context`, error wrapping, transaksi `defer tx.Rollback()`, dan optimistic locking (`version`).
  3. `.agent/skills/postgres-schema-guard/SKILL.md` — Keselarasan skema DBML, `CHECK` constraints (format NIM, rentang `0..100`, `blok_id <> prasyarat_blok_id`), parameterized query `$1..$n`, dan SHA-256 hash pada `refresh_tokens`.
  4. `.agent/skills/react-ts-pragmatic-ui/SKILL.md` — TypeScript strict tanpa `any`, TanStack Query, explicit `loading`/`error`/`empty` states, validasi cell nilai `0–100`, dan UI akademik kontras tinggi.
  5. `.agent/skills/qa-security-verifier/SKILL.md` — Penegakan RBAC & kepemilikan data backend serta daftar wajib table-driven unit test di Go.
  6. `AGENTS.md` — Panduan root repository yang mengikat seluruh sesi ke 5 skill di atas dan `SPEC.md`.
- **Verifikasi & Refleksi:**
  - Seluruh aturan pada 5 skill telah diverifikasi konsistensinya terhadap `SPEC.md` dan DBML `siakad_kedokteran` (termasuk pola regex NIM `^[A-Z][0-9]{2}\.[0-9]{4}\.[0-9]{5}$`, batas SKS 24, batas remedial 70, dan aturan OSCE >= 70).
  - Pemisahan skill berdasarkan domain dan layer menjaga konteks AI tetap fokus dan mencegah pelanggaran aturan bisnis maupun kebocoran SQL/logika antar layer saat implementasi kode dimulai.

---

## Entri #2 — Fase 1: Requirement Analysis (`SPEC.md`, `DESIGN.md`, & DBML)

- **Tanggal:** 2026-12-05
- **Fase:** Requirement Analysis (Pra-Implementasi)
- **Konteks / Prompt:**
  Melakukan analisis kebutuhan teknis menyeluruh atas `SPEC.md`, `DESIGN.md`, dan skema DBML `siakad_kedokteran` tanpa menulis kode implementasi, serta mendokumentasikan hasilnya di `docs/REQUIREMENT-ANALYSIS.md`.
- **Artefak yang Dihasilkan:**
  - `docs/REQUIREMENT-ANALYSIS.md` — Berisi pemetaan 18 tabel & 5 enum (Level 1 s.d. Level 4A), matriks aturan bisnis kritis (penegakan DB vs Service), serta 6 poin ambiguitas & asumsi resmi untuk dicantumkan di `README.md`.
- **Verifikasi & Refleksi:**
  - Seluruh 18 tabel DBML terverifikasi selaras dengan kebutuhan Level 1–3 dan Level 4A.
  - Ditemukan dua catatan sinkronisasi minor (regex NIM `^A12\.\d{4}\.\d{5}$` pada `SPEC.md` vs pola umum pada skill, serta belum adanya seksi halaman khusus Level 4A di `DESIGN.md`) yang sudah didokumentasikan agar konsisten saat implementasi.

---

## Entri #3 — Fase 2: System Design & Fondasi Monorepo

- **Tanggal:** 2026-12-05
- **Fase:** System Design & Project Scaffolding (`feat/phase-2-system-design`)
- **Konteks / Prompt:**
  Merancang dan membangun fondasi monorepo `/backend` (Go Clean Architecture), `/frontend` (React + TS + Vite + TanStack Query), migrasi SQL versioned & seed data PostgreSQL, `docker-compose.yml` + `.env.example`, serta dokumentasi `docs/ARSITEKTUR.md`, `docs/ERD.md`, dan `docs/API.md`.
- **Artefak yang Dihasilkan:**
  - `backend/migrations/000001_init_schema.{up,down}.sql` — 18 tabel, 5 enum, foreign keys, unique indexes, dan `CHECK` constraints (`nim`, rentang `0..100`, `OSCE >= 70`, `blok_id <> prasyarat_blok_id`).
  - `backend/seed/001_seed_data.sql` — Data dummy Prodi Kedokteran (akun demo, mahasiswa, dosen, tahun akademik, blok berjenjang + prasyarat + komponen, master RS, departemen klinik, periode rotasi, kapasitas).
  - `backend/` — Struktur `cmd/api`, `internal/{config,domain,repository,service,handler,middleware}`, dan `Dockerfile`.
  - `frontend/` — Struktur `src/{api,components,features,hooks,routes,types}`, `StateViews.tsx` (loading/error/empty), tema UDINUS (`index.css`), dan `Dockerfile`.
  - `docker-compose.yml` & `.env.example` — Orkestrasi `db`, `db-init` (migrasi + seed idempoten), `backend`, dan `frontend`.
  - `docs/ARSITEKTUR.md`, `docs/ERD.md`, `docs/API.md`.
- **Verifikasi & Refleksi:**
  - `docker compose config` valid; build frontend (`tsc -b && vite build`) dan stack Docker diverifikasi sebelum merge ke `main`.

---

## Entri #4 — Fase 3A: Implementasi Level 1 (Master Data & Kurikulum Blok)

- **Tanggal:** 2026-12-05
- **Fase:** Implementasi Level 1 (`feat/level-1-master-data`)
- **Konteks / Prompt:**
  Mengimplementasikan CRUD REST API Level 1 (`Mahasiswa`, `Dosen`, `TahunAkademik`, `Blok` + `blok_komponen` + `blok_prasyarat`), validasi NIM, total bobot 100% dalam transaksi, deteksi siklus prasyarat, pagination/filter/search, serta antarmuka React + TypeScript + TanStack Query.
- **Artefak yang Dihasilkan:**
  - `backend/migrations/000002_align_nim_check.{up,down}.sql` — Menyelaraskan `CHECK` constraint NIM PostgreSQL dengan regex `^[A-Z][0-9]{2}\.[0-9]{4}\.[0-9]{5}$`.
  - `backend/internal/domain/level1.go`, `repository/{mahasiswa,dosen,tahun_akademik,blok}_repo.go`, `service/{mahasiswa,dosen,tahun_akademik,blok}_service.go`, `handler/{mahasiswa,dosen,tahun_akademik,blok}_handler.go`, `pagination.go`.
  - `frontend/src/components/{Layout,StateViews}.tsx`, `frontend/src/api/level1.ts`, `frontend/src/hooks/useLevel1.ts`, `frontend/src/features/{dashboard/DashboardPage,mahasiswa/MahasiswaPage,blok/BlokPage,dosen/DosenPage}.tsx`.
- **Verifikasi & Koreksi:**
  - `npm run build` (`tsc -b && vite build`) lulus tanpa error.
  - `docker compose up --build -d` berhasil membangun image Go & React serta menjalankan migrasi `000002`.
  - Verifikasi HTTP API: `GET` list/pagination/filter, `POST/PUT/DELETE` Mahasiswa, Dosen, Tahun Akademik, Blok (`200/201`), penolakan format NIM salah (`400`), duplikasi unique (`409`), bobot != 100% (`400`), OSCE min < 70 (`400`), siklus prasyarat (`400`), dan `GET` resource terhapus (`404`) seluruhnya lolos.

---

## Entri #5 — Fase 3B: Implementasi Level 2 (Auth, RBAC, & KRS Blok)

- **Tanggal:** 2026-12-05
- **Fase:** Implementasi Level 2 (`feat/level-2-auth-krs`)
- **Konteks / Prompt:**
  Mengimplementasikan autentikasi JWT + rotasi refresh token (SHA-256), bcrypt password verification, middleware RBAC + kepemilikan data backend, transaksi registrasi KRS Blok (aktif, prasyarat `LULUS`, batas 24 SKS, pengambilan ulang `TIDAK_LULUS`), unit test Go, serta UI Login, Route Guard, dan KRS Blok.
- **Artefak yang Dihasilkan:**
  - `backend/seed/001_seed_data.sql` — Memperbarui hash bcrypt akun demo agar terverifikasi cocok dengan `Password123!`.
  - `backend/internal/domain/level2.go`, `middleware/auth.go`, `repository/{auth,blok_dosen,krs}_repo.go`, `service/{auth,blok_dosen,krs}_service.go`, `handler/{auth,blok_dosen,krs}_handler.go`, `cmd/api/main.go`.
  - `backend/internal/service/{auth_service_test.go,krs_service_test.go}`, `backend/internal/handler/rbac_test.go` — 16 subtest table-driven Go.
  - `frontend/src/api/{auth,authStorage,client,level2}.ts`, `context/AuthContext.tsx`, `routes/ProtectedRoute.tsx`, `features/auth/LoginPage.tsx`, `features/krs/KrsBlokPage.tsx`, `features/blok/BlokDosenPage.tsx`, pembaruan `Layout.tsx` & `DashboardPage.tsx`.
- **Verifikasi & Koreksi:**
  - `go test -v ./...` via Docker: seluruh 16 subtest (`TestRoleAndOwnershipEnforcement`, `TestAuthService_LoginRefreshLogout`, `TestKrsService_Register`) lulus.
  - `npm run build` (`tsc -b && vite build`): lulus tanpa error (`2.41s`).
  - Verifikasi live Docker Compose (`docker compose up --build -d`): seluruh 17 pengecekan endpoint Auth/RBAC/KRS (`401`, `200`, rotasi & reuse token, `403` kepemilikan data, `400` prasyarat/duplikat KRS, `201` registrasi KRS, `200` logout) lolos.

---

## Entri #6 — Fase 3C: Implementasi Level 3 (Penilaian Multi-Komponen, Remedial, Audit Log, & Transkrip)

- **Tanggal:** 2026-12-05
- **Fase:** Implementasi Level 3 (`feat/level-3-penilaian-transkrip`)
- **Konteks / Prompt:**
  Mengimplementasikan sistem penilaian multi-komponen (`MCQ`, `PBL`, `Skills_Lab`, `OSCE`), optimistic locking (`version`), aturan kelulusan wajib (`nilai_akhir >= 60` dan `OSCE >= 70`), remedial maksimal 1x (cap `70.00`), penguncian nilai & `ADMIN_OVERRIDE` + `audit_log_nilai` transaksional, transkrip IPS/IPK berbobot SKS, ekspor CSV/PDF, serta UI matriks penilaian dosen dan transkrip mahasiswa.
- **Artefak yang Dihasilkan:**
  - `backend/internal/domain/level3.go`, `repository/{nilai,transkrip}_repo.go`, `service/{nilai,transkrip}_service.go`, `handler/{nilai,transkrip}_handler.go`, `utils/export_transkrip.go` (CSV & `go-pdf/fpdf`), `service/nilai_transkrip_test.go`, `cmd/api/main.go`.
  - `frontend/src/api/level3.ts`, `hooks/useLevel3.ts`, `features/penilaian/PenilaianPage.tsx`, `features/transkrip/TranskripPage.tsx`, pembaruan `Layout.tsx`, `AppRoutes.tsx`, dan `domain.ts`.
- **Verifikasi & Koreksi:**
  - `go test ./...` & `go build`: seluruh test (`TestNilaiService_MedicalGradingRules`, `TestCalculateTranskrip_WeightedIPKAndRetakeReplacement`, serta test Level 2) lulus.
  - `npm run build` (`tsc -b && vite build`): lulus tanpa error (`2.51s`).
  - Live Docker Compose (`docker compose up --build -d`): terverifikasi rata-rata `83.75` dengan `OSCE=65` berstatus `TIDAK_LULUS`; remedial OSCE `85` terpotong `70.00` menjadi `85.00` (`A`, `LULUS`); remedial ke-2 ditolak (`400`); `lock` menolak dosen (`403`); override tanpa alasan (`400`), stale version (`409`), override valid (`200`) tercatat di `audit_log_nilai`; transkrip (`200`, `403` kepemilikan), ekspor CSV (`text/csv`) dan PDF (`%PDF`, 1842 bytes) seluruhnya lolos.

---

## Entri #7 — Fase 3D: Implementasi Level 4 Jalur A (Penjadwalan Rotasi Koas)

- **Tanggal:** 2026-12-05
- **Fase:** Implementasi Level 4A (`feat/level-4a-rotasi-koas`)
- **Konteks / Prompt:**
  Mengimplementasikan CRUD master `RumahSakit`, `DepartemenKlinik`, `PeriodeRotasi`, dan `KapasitasRotasi`, generator jadwal rotasi otomatis `POST /koas/jadwal/generate` & `POST /rotasi-koas/generate` berbasis Backtracking CSP (MRV + LCV + forward checking), UI manajemen kuota & matriks jadwal koas, serta dokumentasi algoritma di `docs/ARSITEKTUR.md`.
- **Artefak yang Dihasilkan:**
  - `backend/internal/domain/level4a.go`, `repository/koas_repo.go`, `service/koas_service.go`, `handler/koas_handler.go`, `service/koas_service_test.go`, `cmd/api/main.go`.
  - `frontend/src/api/level4a.ts`, `hooks/useLevel4a.ts`, `features/koas/KoasPage.tsx`, pembaruan `Layout.tsx`, `AppRoutes.tsx`, dan `domain.ts`.
  - `docs/ARSITEKTUR.md` — Menambahkan Bab 6 (*Algoritma Penjadwalan Rotasi Koas*, model CSP, heuristik MRV+LCV, kompleksitas waktu & ruang, serta perilaku rollback `422`).
- **Verifikasi & Koreksi:**
  - Memperbaiki deklarasi closure rekursif `backtrack` di `koas_service.go` agar terkompilasi bersih pada Go 1.23.
  - `go test ./...` & `go build`: seluruh test (`TestSolveKoasSchedule` untuk kasus feasible 4 mahasiswa, defisit kuota `422`, periode kurang `422`, dan periode overlap `422`) lulus.
  - `npm run build` (`tsc -b && vite build`): lulus tanpa error (`2.39s`).
  - Live Docker Compose (`docker compose up --build -d`): CRUD master RS (`201/200`), generate angkatan 2022 (`201`, 3 mahasiswa $\rightarrow$ 12 penempatan rotasi), skenario infeasible (`422`) terbukti melakukan rollback penuh tanpa merusak 12 jadwal yang ada, serta RBAC mahasiswa self-only (`200` / `403`) lolos.

---

## Entri #8 — Fase 4: Testing & Verification (`-race` Unit & Integration Suite + Frontend Build)

- **Tanggal:** 2026-12-05
- **Fase:** Testing & Verification (`test/phase-4-verification`)
- **Konteks / Prompt:**
  Menyusun pengujian otomatis menyeluruh untuk seluruh aturan bisnis Level 1–4A di layer service Go (minimal 12 skenario), integration test ke PostgreSQL (`auth`, pagination/filter mahasiswa, transaksi KRS & penilaian), lalu mengeksekusi `go test -v -race ./...` dan `npm run build`.
- **Artefak yang Dihasilkan:**
  - `backend/internal/app/router.go` — Ekstraksi konstruksi router produksi agar dapat dipakai ulang oleh integration test dan `cmd/api/main.go`.
  - `backend/internal/service/{krs_service_test.go,nilai_transkrip_test.go,blok_service_test.go}` — Melengkapi seluruh skenario KRS (syarat terpenuhi, prasyarat belum diambil, prasyarat `TIDAK_LULUS`, SKS > 24, blok sudah `LULUS`/`BELUM_DINILAI`, ambil ulang `TIDAK_LULUS`, status `cuti`/`lulus`/`dropout`), akses dosen non-pengampu (`403`), rata-rata `82.50` dengan `OSCE = 68` (`TIDAK_LULUS`), remedial cap `70.00`, tolak remedial ke-2, lock & `ADMIN_OVERRIDE` + `audit_log_nilai`, serta IPS/IPK berbobot SKS.
  - `backend/internal/integration/api_integration_test.go` — Integration test end-to-end terhadap database PostgreSQL (`TEST_DATABASE_URL`) untuk Auth, rotasi/reuse refresh token, pagination/filter mahasiswa, transaksi KRS, penilaian, remedial, audit log, dan transkrip.
- **Verifikasi:**
  - `go test -v -race ./...` (via Docker `golang:1.23-alpine` + `CGO_ENABLED=1` terhubung ke `siakad_db`): seluruh suite di `internal/handler`, `internal/integration`, dan `internal/service` (**29 test/subtest**) lulus tanpa race condition.
  - `npm run build` (`tsc -b && vite build`) di `/frontend`: lulus tanpa error (`4.47s`).

---

## Entri #9 — Fase 5: Code Review & Security Audit

- **Tanggal:** 2026-12-06
- **Fase:** Code Review, Security Audit, & UX Review
- **Konteks / Prompt:**
  Melakukan audit menyeluruh terhadap `/backend` dan `/frontend` (keamanan/IDOR, parameterized SQL, manajemen secret, optimistic locking `version`, transaksi `defer tx.Rollback()`, larangan `_ = err` di Go, serta kelengkapan `loading`/`error`/`empty` states di React), lalu memperbaiki temuan dan mencatat refleksi.
- **Temuan Audit & Perbaikan yang Dilakukan:**
  1. **Optimistic Locking Ketat (`backend/internal/service/nilai_service.go`):** Pembaruan baris `nilai_komponen` yang sudah ada (nilai awal maupun remedial) sebelumnya masih mengizinkan `version == nil` (fallback ke `existing.Version`). Diperbaiki agar `version` **wajib** disertakan pada setiap pembaruan/remedial (`409 Conflict` bila kosong/stale), dan `LockNilai` memeriksa kecocokan `krs.Version` sebelum early-return. Menambahkan skenario uji `version == nil` $\rightarrow$ `ErrConflict` di `nilai_transkrip_test.go`.
  2. **Error Handling Produksi Go (`transkrip_handler.go`, `db.go`):** Menghapus sisa pengabaian error (`_ = w.Write(data)` dan `_ = db.Close()`) dan menggantinya dengan logging error eksplisit via `log.Printf`.
  3. **Urutan Cleanup Integration Test (`api_integration_test.go`):** Memperbaiki `defer db.Close()` menjadi `t.Cleanup` agar koneksi PostgreSQL tidak tertutup sebelum query pembersihan data test dieksekusi.
  4. **Kelengkapan UX States React (`TranskripPage.tsx`, `DashboardPage.tsx`, `PenilaianPage.tsx`):** Menambahkan `EmptyState` saat data transkrip belum tersedia, melengkapi agregasi `isError` berbasis role di `DashboardPage`, dan mencegah kilasan `EmptyState` saat master blok/TA masih dimuat di `PenilaianPage`.
  5. **Verifikasi IDOR, SQL, & Secrets:** Seluruh endpoint (`mahasiswa`, `blok-dosen`, `krs`, `nilai`, `transkrip`, `koas/jadwal`) terverifikasi menegakkan kepemilikan data & RBAC di backend (`403`); seluruh query memakai placeholder `$1..$n`; zero penggunaan `any` di `/frontend`; tidak ada secret/password hardcoded di luar `.env.example` dan dev fallback lokal `docker-compose.yml`.
- **Verifikasi & Refleksi:**
  - `go test -v ./...` pada suite unit test Go (`handler` & `service`, termasuk verifikasi `version == nil` $\rightarrow$ `409`): **seluruh unit test lulus** *(integration test di-skip karena Docker/PostgreSQL test sedang tidak aktif saat eksekusi)*.
  - Audit berlapis yang mengombinasikan pemindaian statis (`_ =`, raw SQL, `any`, 3-state UI) dan pengujian edge case efektif menutup celah concurrency pada pembaruan nilai sebelum rilis.





