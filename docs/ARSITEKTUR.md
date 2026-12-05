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

---

## 6. Algoritma Penjadwalan Rotasi Koas (Level 4 Jalur A)

Penjadwalan rotasi klinik mahasiswa koas (`SolveKoasSchedule` di [koas_service.go](../backend/internal/service/koas_service.go)) dimodelkan sebagai **Constraint Satisfaction Problem (CSP)** dan diselesaikan dengan **Backtracking Search + Forward Checking + Heuristik MRV & LCV** di dalam satu transaksi database.

### 6.1 Model CSP & Hard Constraints
- **Variabel:** Setiap pasangan `(mahasiswa_i, departemen_wajib_j)` sebanyak $M \times D$ variabel (di mana $M$ = jumlah mahasiswa aktif angkatan target, $D$ = jumlah departemen dengan `wajib = true`).
- **Domain Nilai:** Pasangan `(periode_p, rumah_sakit_r)` yang memenuhi seluruh *hard constraints*:
  1. Setiap mahasiswa mengikuti setiap departemen wajib tepat 1 kali (`UNIQUE(mahasiswa_id, departemen_id)`).
  2. Satu mahasiswa menempati maksimal 1 rotasi per periode (`UNIQUE(mahasiswa_id, periode_id)`) dan **tidak ada rentang tanggal periode yang saling tumpang tindih** (`tanggal_mulai` s.d. `tanggal_selesai`).
  3. Jumlah mahasiswa pada `(departemen_id, rumah_sakit_id, periode_id)` tidak melebihi `kapasitas_rotasi.kuota`.

### 6.2 Strategi Pencarian (MRV + LCV + Forward Checking)
1. **Pre-Validasi Kelayakan Cepat:** Sebelum backtracking dimulai, solver memeriksa:
   - Jumlah periode non-overlap $\ge D$ (menggunakan *greedy interval scheduling* atas `tanggal_selesai`).
   - Total kuota per departemen wajib di seluruh RS dan periode terpilih $\ge M$.
2. **Minimum Remaining Values (MRV):** Pada setiap langkah rekursi, solver memilih variabel `(mahasiswa, departemen)` yang belum terisi dengan **jumlah kandidat slot `(periode, RS)` valid paling sedikit**. Jika ada variabel dengan `0` kandidat (*forward checking*), cabang langsung dipangkas (*prune*) dan melakukan *backtrack*.
3. **Least Constraining Value (LCV):** Kandidat slot `(periode, RS)` diurutkan berdasarkan **sisa kuota tertinggi** terlebih dahulu agar slot RS berkapasitas kecil tidak cepat habis.

### 6.3 Kompleksitas Waktu & Ruang
- **Kompleksitas Waktu:**
  - *Worst-case* teoretis eksponensial: $O\big((P \times R)^{M \times D}\big)$ dengan batas pengaman `maxSteps = 250.000` agar request tidak menggantung.
  - Pada skala angkatan kedokteran standar dengan *forward checking* kuota dan MRV, ruang pencarian terpangkas drastis sehingga eksekusi selesai dalam hitungan milidetik.
- **Kompleksitas Ruang:**
  - $O(M \times D + D \times R \times P + P^2)$ untuk menyimpan array status penugasan variabel, matriks sisa kuota `remQuota[D][R][P]`, matriks overlap tanggal periode `overlaps[P][P]`, serta stack rekursi dengan kedalaman maksimal $M \times D$.

### 6.4 Perilaku Saat Solusi Tidak Ditemukan (*Infeasible*)
- Seluruh proses (`SELECT ... FOR UPDATE`, penghapusan jadwal lama angkatan target, dan penyisipan jadwal baru) berjalan dalam **satu transaksi PostgreSQL** (`defer tx.Rollback()`).
- Apabila kapasitas RS/departemen kurang, periode terlalu sedikit, rentang tanggal periode tumpang tindih, atau kombinasi tidak memiliki solusi yang memenuhi seluruh constraint, transaksi di-*rollback* sepenuhnya (**tidak ada data jadwal parsial yang tersimpan**) dan API mengembalikan **`422 Unprocessable Entity`** beserta pesan diagnostik yang menjelaskan penyebab kegagalan.
