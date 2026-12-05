# Arsitektur Sistem (`siakad_kedokteran`)

Dokumen ini menjelaskan keputusan arsitektur, struktur berlapis backend Go, manajemen state frontend React, strategi transaksi & konkurensi PostgreSQL, serta *trade-off* desain untuk **SIAKAD Program Studi Kedokteran** (Level 1–3 & Level 4 Jalur A).

---

## 1. Gambaran Umum Arsitektur

```mermaid
flowchart LR
    UI["Frontend React + TS\n(Vite + TanStack Query)"] -->|HTTP JSON + JWT| API["Backend Go API\n(chi router + RBAC Middleware)"]
    API --> SVC["Service Layer\n(Business Rules + Tx Orchestration)"]
    SVC --> REPO["Repository Layer\n(Parameterized SQL $1..$n)"]
    REPO --> DB[("PostgreSQL 16\n(ACID + CHECK + Unique Indexes)")]
```

---

## 2. Arsitektur Berlapis Backend Go (`/backend`)

Backend menerapkan *Clean Layered Architecture* yang ketat untuk memisahkan transport HTTP, aturan bisnis domain kedokteran, dan akses data:

1. **`cmd/api/main.go` & `internal/config/`**
   - Entrypoint aplikasi, memuat konfigurasi via environment variables (`.env.example`), inisialisasi pool PostgreSQL, merakit *dependency injection* (`repository` $\rightarrow$ `service` $\rightarrow$ `handler`), dan menjalankan *graceful shutdown*.
2. **`internal/middleware/`**
   - **JWT Authentication:** Memvalidasi *Bearer access token* dan menyuntikkan `user_id` serta `role` ke `context.Context`.
   - **RBAC Guard:** Menolak akses di level route (`403 Forbidden`) sebelum menyentuh handler bila role tidak sesuai (`admin_akademik`, `dosen`, `mahasiswa`).
   - **CORS & Request Logging:** Pengaturan origin yang diizinkan dan *request tracing*.
3. **`internal/handler/`**
   - Parse & validasi format payload JSON/query parameter (`page`, `limit`, `search`, `filter`).
   - Meneruskan `r.Context()` ke `service` dan memetakan `domain.Err*` ke HTTP status code (`400`, `401`, `403`, `404`, `409`, `422`, `500`).
   - **Batasan:** Tidak boleh ada query SQL maupun logika bisnis di layer ini.
4. **`internal/service/`**
   - Pusat seluruh aturan bisnis lintas tabel: validasi total bobot komponen `100%`, deteksi siklus prasyarat blok, pengecekan KRS 24 SKS & kelulusan prasyarat, kalkulasi nilai efektif remedial (`min(nilai_remedial, 70)`), kelulusan wajib OSCE $\ge 70$, pencatatan `audit_log_nilai`, kalkulasi IPS/IPK, dan *Backtracking CSP (MRV + LCV)* untuk rotasi koas.
5. **`internal/repository/`**
   - Eksekusi SQL PostgreSQL menggunakan **parameterized query (`$1, $2, ...`)** via `database/sql` + `pgx/v5/stdlib`.
6. **`internal/domain/`**
   - Definisi struct entitas, enum, serta sentinel errors (`ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`, `ErrUnprocessable`).

---

## 3. Manajemen State & Data Fetching Frontend (`/frontend`)

Frontend dibangun dengan **React + TypeScript (strict mode tanpa `any`)** mengikuti pedoman visual UDINUS pada [DESIGN.md](../DESIGN.md):

- **Server State (TanStack Query):** Seluruh data API dikelola dengan `useQuery` dan `useMutation` beserta *cache invalidation* terarah setelah mutasi berhasil (mis. invalidate `['krs']` atau `['nilai', krsBlokId]`).
- **Explicit 3-State Rendering:** Setiap halaman/tabel wajib merender `LoadingState`, `ErrorState` (disertai tombol *Retry*), dan `EmptyState` secara eksplisit melalui komponen standar di `src/components/StateViews.tsx`.
- **Client-Side Guard + Server Enforcement:** Form input nilai memvalidasi rentang `0–100` per sel dan memberi indikator status komponen secara real-time, namun otoritas validasi tetap berada di backend.
- **Auth Session:** Access token disimpan di memory/context aplikasi dan diperbarui melalui endpoint `/auth/refresh` saat kedaluwarsa.

---

## 4. Strategi Transaksi & Optimistic Locking

### 4.1 Transaksi ACID Multi-Tabel
Operasi yang menyentuh lebih dari satu tabel atau rentan *race condition* wajib dibungkus transaksi PostgreSQL (`tx, err := db.BeginTx(ctx, nil)` + `defer tx.Rollback()`):
1. **Simpan Blok + Komponen + Prasyarat:** Menjamin total bobot `= 100.00%` tersimpan atomik.
2. **Registrasi KRS Blok:** Mengecek status `aktif`, prasyarat `LULUS`, attempt sebelumnya, dan batas `24 SKS` secara atomik sebelum `INSERT`.
3. **Input/Update Nilai & Remedial:** Menyimpan `nilai_komponen`, menyisipkan baris *append-only* ke `audit_log_nilai`, serta menghitung ulang `nilai_akhir`, `nilai_huruf`, dan `status` pada `krs_blok` dalam **satu transaksi**.
4. **Generate Jadwal Rotasi Koas:** Jika solusi tidak ditemukan (*infeasible*) atau kuota terlampaui, seluruh penempatan di-rollback dan API mengembalikan `422 Unprocessable Entity`.

### 4.2 Optimistic Locking (`version`)
Tabel `krs_blok` dan `nilai_komponen` memiliki kolom `version integer NOT NULL DEFAULT 1`:
- Setiap pembaruan menyertakan `WHERE id = $1 AND version = $2` dan menaikkan `version = version + 1`.
- Jika `RowsAffected() == 0` padahal baris ada, service mengembalikan `domain.ErrConflict` (`409 Conflict`), mencegah *lost update* saat dua pengguna (misal dosen & admin) mengubah data yang sama secara bersamaan.

---

## 5. Trade-Off Desain

| Keputusan | Alasan Pemilihan | Trade-Off & Mitigasi |
| :--- | :--- | :--- |
| **`database/sql` + `pgx/v5/stdlib` (SQL eksplisit tanpa ORM berat)** | Kontrol penuh atas query parameterized, transaksi `BeginTx`, `RowsAffected()` untuk optimistic locking, dan performa tinggi. | Penulisan query SQL lebih manual dibanding ORM; dimitigasi dengan memusatkan seluruh SQL di `internal/repository` dan `postgres-schema-guard`. |
| **Aturan bisnis lintas baris di Go Service Layer (bukan stored procedure/trigger)** | Mudah diuji menggunakan *table-driven unit tests* Go (`qa-security-verifier`), mudah dibaca, dan tidak mengikat logika bisnis ke dialek PL/pgSQL. | Aplikasi lain yang menulis langsung ke DB bisa melewati aturan service; dimitigasi dengan tetap memasang `CHECK` constraint & `UNIQUE` index di PostgreSQL untuk integritas dasar. |
| **Backtracking CSP (MRV + LCV) untuk Rotasi Koas** | Menghasilkan penjadwalan eksak yang menjamin seluruh *hard constraints* (departemen wajib 1x, tanpa overlap periode, kapasitas RS) terpenuhi atau gagal secara deterministik (`422`). | Kompleksitas teoretis eksponensial pada skala sangat besar; dimitigasi dengan *forward checking* kuota serta pengurutan variabel MRV yang menyelesaikan skala angkatan standar dalam milidetik. |
| **Refresh Token disimpan sebagai hash SHA-256** | Bila tabel `refresh_tokens` bocor, penyerang tetap tidak dapat memakai token mentah untuk memperbarui sesi. | Memerlukan komputasi hash setiap refresh/logout (overhead sangat kecil). |
