# Spesifikasi Teknis: Sistem Akademik Program Studi Kedokteran (`siakad_kedokteran`)

Dokumen ini menjadi *Single Source of Truth* (SSOT) yang menyelaraskan kebutuhan fungsional dari brief tes yang telah dirancang, mencakup **Level 1 hingga Level 3** serta **Level 4 Jalur A (Penjadwalan Rotasi Koas)**.

---

## 1. Arsitektur & Stack Teknologi

### 1.1 Tech Stack
* **Backend:** Golang (struktur berlapis: `handler` $\rightarrow$ `service` $\rightarrow$ `repository`).
* **Database:** PostgreSQL (menggunakan *versioned migrations*, `uuid` primary key via `gen_random_uuid()`, indeks komposit, dan transaksi ACID untuk operasi multi-tabel).
* **Frontend:** ReactJS + TypeScript (Vite, state management & server-state caching seperti TanStack Query).
* **Infrastruktur:** Docker & Docker Compose (`docker compose up` menjalankan seluruh service: `db`, `backend`, `frontend`).

### 1.2 Ketentuan Teknis Wajib
1. **Context & Error Handling (Go):** Setiap pemanggilan lintas layer (`handler` $\rightarrow$ `service` $\rightarrow$ `repository`) wajib meneruskan `context.Context`. Dilarang menelan error (*silent error*); gunakan *error wrapping* (`fmt.Errorf("...: %w", err)`) dan mapping ke HTTP status code yang akurat.
2. **Keamanan & Otorisasi:**
   * Tidak ada kredensial/secret di repository (gunakan `.env.example`).
   * Password di-hash menggunakan `bcrypt` atau `argon2id`.
   * Refresh token disimpan dalam bentuk hash (`refresh_tokens.token_hash`), bukan plaintext.
   * Validasi input dilakukan di sisi server (backend).
   * Pengecekan RBAC dan kepemilikan data wajib ditegakkan di middleware & service backend.
3. **Konkurensi:** Kolom `version` pada `krs_blok` dan `nilai_komponen` digunakan untuk *optimistic locking* guna mencegah konflik pembaruan bersamaan.

---

## 2. Asumsi Teknis & Akademik (Menjawab Ambiguitas Brief)

1. **Konversi Nilai Huruf ke Bobot IPK (`konversi_nilai`):**
   * `A` ($\ge 80.00$) = `4.00`
   * `B+` ($\ge 75.00$) = `3.50`
   * `B` ($\ge 70.00$) = `3.00`
   * `C+` ($\ge 65.00$) = `2.50`
   * `C` ($\ge 60.00$) = `2.00`
   * `D` ($\ge 50.00$) = `1.00`
   * `E` ($< 50.00$) = `0.00`
2. **Perhitungan IPS dan IPK:**
   * **IPS (Indeks Prestasi Semester):** Dihitung dari seluruh blok yang telah memiliki status final (`LULUS` atau `TIDAK_LULUS`) pada satu `tahun_akademik_id` dan `semester_ambil` tertentu:
     $$\text{IPS} = \frac{\sum (\text{bobot\_ipk} \times \text{SKS})}{\sum \text{SKS}}$$
   * **IPK (Indeks Prestasi Kumulatif):** Dihitung dari riwayat pengambilan **terakhir (`attempt_ke` tertinggi)** untuk setiap `blok_id` yang sudah berstatus final (`LULUS` atau `TIDAK_LULUS`). Jika mahasiswa mengulang blok dan lulus pada percobaan ke-2, nilai percobaan ke-2 menggantikan percobaan ke-1 dalam perhitungan IPK.
3. **Nilai Minimal Komponen (`blok_komponen`):**
   * Untuk komponen `OSCE`, `nilai_minimal_lulus` wajib minimal `70.00`.
   * Untuk komponen non-OSCE (`MCQ`, `PBL`, `Skills_Lab`), `nilai_minimal_lulus` default adalah `60.00`.
4. **Penguncian Nilai (`krs_blok.is_locked`):**
   * Nilai dianggap terkunci apabila `krs_blok.is_locked = true` (dapat dikunci oleh `admin_akademik` atau setelah finalisasi nilai blok). Setelah terkunci, `dosen` tidak lagi dapat mengubah nilai; hanya `admin_akademik` yang dapat melakukan `ADMIN_OVERRIDE` dengan alasan wajib.
5. **Syarat Mahasiswa Koas (Level 4A):**
   * Penjadwalan rotasi koas hanya memproses mahasiswa yang memenuhi kriteria kelayakan klinik (misalnya status `aktif` pada angkatan profesi/koas yang dipilih).

---

## 3. Spesifikasi Fungsional Per Level

### Level 1: Fondasi & Master Data

#### 3.1 Entitas & Validasi Backend
1. **Mahasiswa (`mahasiswa`):**
   * `nim`: Unik, wajib sesuai pola regex `^A12\.\d{4}\.\d{5}$` (contoh: `A12.2024.00001`).
   * `nama`: Wajib, maksimal 150 karakter.
   * `email`: Unik, format email valid.
   * `angkatan`: Integer tahun masuk (mis. `2024`).
   * `status`: Enum (`aktif`, `cuti`, `lulus`, `dropout`), default `aktif`.
   * `user_id`: Opsional saat pembuatan profil awal, unik jika tertaut ke tabel `users`.
2. **Blok & Komponen Penilaian (`blok`, `blok_komponen`, `blok_prasyarat`):**
   * `kode`: Unik (contoh: `BLK-1.1`), `nama`, `sks` ($> 0$), `semester` ($1\dots8$).
   * `komponen`: Array minimal 1 komponen (`MCQ`, `PBL`, `Skills_Lab`, `OSCE`), unik per blok.
   * **Validasi Bobot:** Jumlah seluruh `bobot` komponen dalam satu blok **harus tepat `100.00`** (disimpan atomik dalam satu transaksi database bersama pembuatan/pembaruan blok).
   * **Validasi OSCE:** Jika `nama_komponen == 'OSCE'`, `nilai_minimal_lulus` otomatis atau wajib divalidasi $\ge 70.00$.
   * **Prasyarat Blok:** `blok_id != prasyarat_blok_id` dan mencegah *circular dependency* (siklus graf prasyarat) di service layer.
3. **Dosen (`dosen`):**
   * `nip`: Unik, wajib diisi.
   * `nama`: Wajib diisi.
   * `email`: Unik, format email valid.
4. **Tahun Akademik (`tahun_akademik`):**
   * Master periode akademik (`kode` unik, `tahun_mulai`, `tahun_selesai`, `semester` 1 atau 2, `is_aktif`).

#### 3.2 Fitur Query List & Standar Respons API
* Mendukung query parameter: `page`, `limit`, `search` (pencarian nama/kode/NIM/NIP), dan `filter` (misal: `status`, `angkatan`, `semester`).
* **HTTP Status Code:**
  * `200 OK` / `201 Created` untuk operasi sukses.
  * `400 Bad Request` untuk pelanggaran aturan bisnis atau validasi format.
  * `401 Unauthorized` / `403 Forbidden` untuk masalah autentikasi/otorisasi.
  * `404 Not Found` untuk resource tidak ditemukan.
  * `409 Conflict` untuk duplikasi unique key (NIM/email/kode blok) atau bentrok *optimistic locking*.

#### 3.3 Frontend Level 1 (React)
* Halaman daftar + form Tambah/Ubah/Hapus untuk **Mahasiswa** dan **Blok** (termasuk input dinamis daftar komponen penilaian beserta indikator real-time total bobot = 100%).
* Setiap halaman wajib menampilkan **Loading state** (skeleton/spinner), **Error state** (pesan error API yang jelas), dan **Empty state** (ketika data kosong/hasil pencarian nihil).

---

### Level 2: Autentikasi, Otorisasi, dan KRS Blok

#### 3.4 Autentikasi & RBAC
* **Endpoint Auth:**
  * `POST /api/v1/auth/login`: Mengembalikan `access_token` (JWT berumur pendek, mis. 15 menit) dan `refresh_token` (berumur panjang, mis. 7 hari; disimpan hashed di `refresh_tokens`).
  * `POST /api/v1/auth/refresh`: Rotasi token (memvalidasi hash token, memeriksa `revoked = false` dan `expires_at > now()`).
  * `POST /api/v1/auth/logout`: Menandai `revoked = true` pada `refresh_tokens`.
* **Matriks Hak Akses (Backend Enforcement):**
  * `admin_akademik`: Akses penuh ke seluruh master data, penugasan dosen (`blok_dosen`), override nilai terkunci, dan generator rotasi koas.
  * `dosen`: Hanya dapat melihat daftar mahasiswa dan menginput/mengubah nilai untuk `blok_id` dan `tahun_akademik_id` yang terdaftar pada tabel `blok_dosen` miliknya.
  * `mahasiswa`: Hanya dapat melihat profil sendiri, melakukan KRS Blok untuk dirinya sendiri, serta melihat nilai dan transkrip miliknya sendiri.

#### 3.5 Aturan Bisnis Registrasi Blok (`krs_blok`)
Proses registrasi blok berjalan dalam satu **transaksi database** dengan pengecekan berurutan:
1. **Status Mahasiswa:** `mahasiswa.status` wajib `'aktif'`. Jika `'cuti'`, `'lulus'`, atau `'dropout'`, tolak dengan `400 Bad Request`.
2. **Validasi Prasyarat:** Periksa seluruh `prasyarat_blok_id` di `blok_prasyarat` untuk blok yang diambil. Mahasiswa wajib memiliki record di `krs_blok` dengan `status = 'LULUS'` untuk setiap blok prasyarat tersebut.
3. **Validasi Pengambilan Ulang:**
   * Jika mahasiswa belum pernah mengambil `blok_id` tersebut $\rightarrow$ `attempt_ke = 1`.
   * Jika sudah pernah mengambil:
     * Apabila ada attempt yang masih `'BELUM_DINILAI'` atau sudah `'LULUS'` $\rightarrow$ tolak (`400 Bad Request`: tidak boleh mengambil blok yang sama dua kali kecuali sebelumnya tidak lulus).
     * Apabila attempt terakhir berstatus `'TIDAK_LULUS'` $\rightarrow$ izinkan dengan `attempt_ke = attempt_sebelumnya + 1`.
4. **Batas Maksimal SKS:** Hitung total `blok.sks` pada `krs_blok` untuk `(mahasiswa_id, semester_ambil, tahun_akademik_id)` ditambah SKS blok baru. Total **tidak boleh melebihi 24 SKS**.

#### 3.6 Frontend & Testing Level 2
* Halaman Login, penyimpanan sesi aman, dan *Route Guard* berdasarkan role (`admin_akademik`, `dosen`, `mahasiswa`).
* Halaman **KRS Blok** untuk mahasiswa (menampilkan blok tersedia, status prasyarat terpenuhi/belum, counter SKS berjalan maksimal 24 SKS).
* **Unit Test Backend (Minimal 8 Test Case):** Mencakup skenario sukses, mahasiswa status `cuti`/`lulus`/`dropout`, SKS melebihi 24, prasyarat belum lulus, mengambil ulang blok yang sudah `LULUS`, mengambil ulang blok yang `TIDAK_LULUS` (sukses `attempt_ke = 2`), dan pengujian otorisasi role.

---

### Level 3: Penilaian Multi-Komponen, Remedial, Audit Log, & Transkrip

#### 3.7 Input Nilai, Remedial, & Kalkulasi Kelulusan
1. **Validasi Kepemilikan:** Pastikan `blok_komponen_id` milik `blok_id` yang sama dengan `krs_blok`, dan `dosen` memiliki penugasan aktif di `blok_dosen` (kecuali `admin_akademik`).
2. **Cek Status Kunci:** Jika `krs_blok.is_locked == true`:
   * Tolak permintaan dari `dosen` dengan `403 Forbidden`.
   * Izinkan `admin_akademik` hanya jika field `alasan` diisi (tidak kosong), dicatat sebagai `ADMIN_OVERRIDE`.
3. **Aturan Remedial (`nilai_komponen`):**
   * Setiap komponen maksimal memiliki **satu kali** kesempatan remedial (`nilai_remedial`). Jika `nilai_remedial` sudah terisi, tolak input remedial kedua (kecuali override admin).
   * Remedial hanya boleh diinput jika `nilai_awal < blok_komponen.nilai_minimal_lulus`.
   * **Perhitungan `nilai_efektif`:**
     * Jika `nilai_remedial == NULL`: $\text{nilai\_efektif} = \text{nilai\_awal}$.
     * Jika `nilai_remedial != NULL`: $\text{nilai\_efektif} = \min(\text{nilai\_remedial}, 70.00)$.
4. **Kalkulasi Nilai Akhir & Status Kelulusan Blok (`krs_blok`):**
   * Dihitung otomatis setiap kali ada komponen yang dinilai/diubah:
     $$\text{nilai\_akhir} = \sum \left( \text{nilai\_efektif}_i \times \frac{\text{bobot}_i}{100} \right)$$
   * **Penentuan `status`:**
     * Jika belum semua komponen wajib memiliki `nilai_efektif` $\rightarrow$ `BELUM_DINILAI`.
     * Jika seluruh komponen wajib sudah dinilai:
       * Wajib memenuhi **SEMUA** syarat berikut:
         1. $\text{nilai\_akhir} \ge 60.00$
         2. Untuk setiap komponen wajib: $\text{nilai\_efektif}_i \ge \text{nilai\_minimal\_lulus}_i$ (dimana komponen `OSCE` minimal `70.00`, dan komponen lainnya minimal `60.00`).
       * Jika semua syarat terpenuhi $\rightarrow$ `LULUS`, konversi `nilai_akhir` ke `nilai_huruf` berdasarkan `konversi_nilai`.
       * Jika salah satu syarat gagal (meskipun $\text{nilai\_akhir} \ge 80$) $\rightarrow$ `TIDAK_LULUS` (tetap hitung `nilai_huruf` sesuai rentang atau simpan nilai aktual untuk transparansi transkrip).

#### 3.8 Audit Log Nilai (`audit_log_nilai`)
* Setiap operasi insert/update pada `nilai_komponen` wajib menyisipkan baris baru ke `audit_log_nilai` dalam **transaksi database yang sama**.
* Menyimpan: `nilai_komponen_id`, `diubah_oleh` (`user_id`), `jenis_perubahan` (`INPUT_NILAI`, `UPDATE_NILAI`, `INPUT_REMEDIAL`, `ADMIN_OVERRIDE`), `nilai_lama`, `nilai_baru`, dan `alasan`.
* Endpoint API hanya menyediakan operasi `GET` (read-only); tidak ada endpoint `PUT`/`DELETE` untuk `audit_log_nilai`.

#### 3.9 Frontend & Testing Level 3
* **Dosen:** Tabel matriks input nilai per mahasiswa dan komponen (`MCQ`, `PBL`, `Skills_Lab`, `OSCE`) dengan validasi rentang angka `0–100` per sel, tombol input remedial (aktif hanya jika nilai awal di bawah batas lulus komponen), serta indikator status kelulusan real-time.
* **Mahasiswa:** Halaman Transkrip Akademik yang menampilkan daftar blok per semester, rincian nilai komponen, status lulus/tidak lulus, IPS per semester, IPK kumulatif, serta tombol **Ekspor ke CSV dan PDF**.
* **Unit Test Backend:** Kasus rata-rata tinggi (mis. `82.5`) namun komponen `OSCE = 68` ($\rightarrow$ `TIDAK_LULUS`), kasus remedial nilai `85` yang terpotong menjadi `nilai_efektif = 70`, pencatatan audit log saat override admin, dan akurasi perhitungan IPK berbobot SKS.

---

### Level 4 Jalur A: Penjadwalan Rotasi Koas

#### 3.10 Entitas & Endpoint Generator
* **Master Data:** `rumah_sakit`, `departemen_klinik` (`durasi_minggu`, `wajib`), `periode_rotasi` (`tanggal_mulai`, `tanggal_selesai`), dan `kapasitas_rotasi` (`kuota` per kombinasi departemen, rumah sakit, dan periode).
* **Endpoint Utama:** `POST /api/v1/koas/jadwal/generate`
  * Payload: `{ "angkatan": 2022, "periode_ids": [...] }`.
  * Dijalankan dalam satu transaksi database.

#### 3.11 Constraint & Algoritma Penjadwalan
1. **Hard Constraints:**
   * Setiap mahasiswa target wajib dijadwalkan ke **seluruh departemen dengan `wajib = true` tepat satu kali** (`UNIQUE(mahasiswa_id, departemen_id)`).
   * Satu mahasiswa hanya dapat menempati **maksimal satu departemen/rumah sakit dalam satu periode** (`UNIQUE(mahasiswa_id, periode_id)`) dan tidak boleh ada rentang tanggal periode yang saling tumpang tindih (*overlapping*).
   * Jumlah mahasiswa yang ditempatkan pada `(departemen_id, rumah_sakit_id, periode_id)` tidak boleh melebihi `kapasitas_rotasi.kuota`.
2. **Strategi Algoritma (Backtracking CSP dengan Heuristik MRV):**
   * Penjadwalan dimodelkan sebagai *Constraint Satisfaction Problem* (CSP) menggunakan algoritma **Backtracking Search** yang dioptimalkan dengan heuristik **Minimum Remaining Values (MRV)** (memprioritaskan pasangan `(mahasiswa, departemen)` dengan pilihan slot `(periode, rumah_sakit)` paling sedikit terlebih dahulu) dan **Least Constraining Value (LCV)** (memilih rumah sakit dengan sisa kuota terbanyak).
   * **Kompleksitas:** Kasus terburuk eksponensial $O((P \times R)^{M \times D})$ di mana $M$ = jumlah mahasiswa, $D$ = jumlah departemen wajib, $P$ = jumlah periode, dan $R$ = jumlah rumah sakit; namun dengan pemangkasan *forward checking* kuota dan MRV, solusi ditemukan dalam hitungan milidetik untuk skala angkatan standar.
   * **Penanganan Tanpa Solusi (*Infeasible*):** Jika total kuota tersedia lebih kecil dari jumlah mahasiswa atau kombinasi periode tidak mencukupi jumlah departemen wajib, transaksi di-*rollback* sepenuhnya dan API mengembalikan `422 Unprocessable Entity` beserta rincian diagnostik (misal: departemen atau periode mana yang mengalami defisit kuota).

---

## 4. Ringkasan Endpoint API Utama

| Method | Endpoint | Role | Deskripsi |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/auth/login` | Public | Login & dapatkan access + refresh token |
| `POST` | `/api/v1/auth/refresh` | Public | Perbarui access token menggunakan refresh token |
| `POST` | `/api/v1/auth/logout` | Authenticated | Revoke refresh token |
| `GET/POST` | `/api/v1/mahasiswa` | Admin | List (pagination, search, filter) & tambah mahasiswa |
| `GET/PUT/DELETE` | `/api/v1/mahasiswa/:id` | Admin / Self (GET) | Detail, update, hapus mahasiswa |
| `GET/POST` | `/api/v1/dosen` | Admin | List & tambah dosen |
| `GET/POST` | `/api/v1/blok` | Authenticated (GET) / Admin (POST) | List blok + komponen & buat blok baru (total bobot 100) |
| `PUT/DELETE` | `/api/v1/blok/:id` | Admin | Update & hapus blok |
| `POST` | `/api/v1/blok/:id/dosen` | Admin | Tugaskan dosen pengampu blok pada tahun akademik |
| `GET/POST` | `/api/v1/krs` | Mahasiswa / Admin | Lihat KRS & registrasi blok baru (validasi 24 SKS & prasyarat) |
| `GET` | `/api/v1/dosen/blok/:blokId/peserta` | Dosen / Admin | Daftar mahasiswa peserta blok untuk input nilai |
| `PUT` | `/api/v1/nilai/:krsBlokId` | Dosen / Admin | Input/update nilai komponen, remedial, & hitung kelulusan |
| `POST` | `/api/v1/nilai/:krsBlokId/lock` | Admin | Kunci nilai blok (`is_locked = true`) |
| `GET` | `/api/v1/nilai/:krsBlokId/audit-logs` | Admin / Dosen | Riwayat audit perubahan nilai |
| `GET` | `/api/v1/transkrip/:mahasiswaId` | Mahasiswa (Self) / Admin | Data transkrip lengkap, IPS, dan IPK |
| `GET` | `/api/v1/transkrip/:mahasiswaId/export` | Mahasiswa (Self) / Admin | Ekspor transkrip (`?format=pdf` atau `?format=csv`) |
| `POST` | `/api/v1/koas/jadwal/generate` | Admin | Generate jadwal rotasi koas otomatis per angkatan |
| `GET` | `/api/v1/koas/jadwal` | Authenticated | Lihat jadwal rotasi koas (filter per angkatan/mahasiswa/RS) |

---

## 5. Struktur Direktori Repository

```text
/
├── backend/
│   ├── cmd/api/main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── database/
│   │   ├── domain/          # Struct model & interface repository/service
│   │   ├── repository/      # Query PostgreSQL & transaksi
│   │   ├── service/         # Aturan bisnis (KRS, kelulusan OSCE, remedial, CSP koas)
│   │   ├── handler/         # HTTP handlers & validasi request
│   │   ├── middleware/      # JWT Auth, RBAC, CORS, Logger
│   │   └── utils/           # Hash password, JWT helper, CSV/PDF exporter
│   ├── migrations/          # Versioned SQL migrations (up & down) + seed data
│   ├── Dockerfile
│   └── go.mod
├── frontend/
│   ├── src/
│   │   ├── api/             # Axios/Fetch client + interceptor refresh token
│   │   ├── components/      # Reusable UI (LoadingState, ErrorState, EmptyState)
│   │   ├── context/         # AuthContext & role management
│   │   ├── pages/           # Admin, Dosen, Mahasiswa, & Koas pages
│   │   └── routes/          # ProtectedRoute & RoleGuard
│   ├── Dockerfile
│   └── package.json
├── docs/
│   ├── SPEC.md              # Dokumen spesifikasi ini
│   ├── ARSITEKTUR.md        # Diagram arsitektur, keputusan desain, & trade-off
│   ├── ERD.md               # Skema DBML & diagram relasi database
│   ├── API.md               # Dokumentasi detail request/response API
│   └── AI-USAGE-LOG.md      # Log penggunaan Antigravity (wajib min. 5 entri + refleksi)
├── .env.example
├── AGENTS.md                # Instruksi aturan coding & arsitektur untuk Antigravity
├── docker-compose.yml
└── README.md
```

---

## 6. Skema Database (DBML)

```dbml
Project siakad_kedokteran {
  database_type: 'PostgreSQL'
  Note: '''
    Sistem Akademik Program Studi Kedokteran.
    Mencakup Level 1-3 dan Level 4 Jalur A (Rotasi Koas).
    Aturan bisnis lintas baris ditangani oleh Go Service Layer
    menggunakan transaksi PostgreSQL.
  '''
}

// =====================================================
// 1. ENUMS
// =====================================================

Enum user_role {
  admin_akademik
  dosen
  mahasiswa
}

Enum status_mahasiswa {
  aktif
  cuti
  lulus
  dropout
}

Enum jenis_komponen {
  MCQ
  PBL
  Skills_Lab
  OSCE
}

Enum status_kelulusan {
  BELUM_DINILAI
  LULUS
  TIDAK_LULUS
}

Enum jenis_perubahan_nilai {
  INPUT_NILAI
  UPDATE_NILAI
  INPUT_REMEDIAL
  ADMIN_OVERRIDE
}

// =====================================================
// 2. AUTHENTICATION & USER MANAGEMENT
// =====================================================

Table users {
  id uuid [pk, default: `gen_random_uuid()`]
  email varchar(150) [not null, unique]
  password_hash text [not null]
  role user_role [not null]

  created_at timestamptz [not null, default: `now()`]
  updated_at timestamptz [not null, default: `now()`]

  Note: 'Akun autentikasi utama untuk seluruh role.'
}

Table refresh_tokens {
  id uuid [pk, default: `gen_random_uuid()`]
  user_id uuid [not null, ref: > users.id]
  token_hash text [not null, unique]
  expires_at timestamptz [not null]
  revoked boolean [not null, default: false]
  created_at timestamptz [not null, default: `now()`]

  indexes {
    user_id
    expires_at
  }

  Note: 'Simpan hash token, bukan refresh token dalam bentuk plaintext.'
}

// =====================================================
// 3. MASTER DATA
// =====================================================

Table mahasiswa {
  id uuid [pk, default: `gen_random_uuid()`]
  user_id uuid [unique, ref: - users.id]

  nim varchar(20) [not null, unique]
  nama varchar(150) [not null]
  email varchar(150) [not null, unique]
  angkatan int [not null]
  status status_mahasiswa [not null, default: 'aktif']

  created_at timestamptz [not null, default: `now()`]
  updated_at timestamptz [not null, default: `now()`]

  indexes {
    nama
    (angkatan, status)
  }

  Note: '''
    user_id nullable karena profil mahasiswa dapat dibuat
    sebelum akun login diberikan.
    Format NIM divalidasi menggunakan regex di backend
    dan dapat diperkuat dengan CHECK PostgreSQL.
  '''
}

Table dosen {
  id uuid [pk, default: `gen_random_uuid()`]
  user_id uuid [unique, ref: - users.id]

  nip varchar(30) [not null, unique]
  nama varchar(150) [not null]
  email varchar(150) [not null, unique]

  created_at timestamptz [not null, default: `now()`]
  updated_at timestamptz [not null, default: `now()`]

  indexes {
    nama
  }

  Note: 'Profil dosen terpisah dari akun autentikasi.'
}

// =====================================================
// 4. MASTER TAHUN AKADEMIK
// =====================================================

Table tahun_akademik {
  id uuid [pk, default: `gen_random_uuid()`]
  kode varchar(15) [not null, unique, note: 'Contoh: 2026/2027-1']
  tahun_mulai int [not null]
  tahun_selesai int [not null]
  semester int [not null, note: '1 atau 2']
  tanggal_mulai date [not null]
  tanggal_selesai date [not null]
  is_aktif boolean [not null, default: false]

  created_at timestamptz [not null, default: `now()`]

  indexes {
    (tahun_mulai, semester)
    is_aktif
  }

  Note: 'Master periode akademik agar tidak menyimpan tahun akademik sebagai teks berulang.'
}

// =====================================================
// 5. KURIKULUM BERBASIS BLOK
// =====================================================

Table blok {
  id uuid [pk, default: `gen_random_uuid()`]
  kode varchar(20) [not null, unique, note: 'Contoh: BLK-1.1']
  nama varchar(150) [not null]
  sks int [not null]
  semester int [not null, note: 'Semester kurikulum']

  created_at timestamptz [not null, default: `now()`]
  updated_at timestamptz [not null, default: `now()`]

  indexes {
    semester
  }

  Note: 'Master blok kurikulum pendidikan sarjana kedokteran.'
}

Table blok_prasyarat {
  blok_id uuid [not null, ref: > blok.id]
  prasyarat_blok_id uuid [not null, ref: > blok.id]

  indexes {
    (blok_id, prasyarat_blok_id) [pk]
    prasyarat_blok_id
  }

  Note: '''
    Constraint tambahan:
    blok_id <> prasyarat_blok_id.
    Siklus prasyarat harus dicegah melalui validasi service.
  '''
}

Table blok_komponen {
  id uuid [pk, default: `gen_random_uuid()`]
  blok_id uuid [not null, ref: > blok.id]

  nama_komponen jenis_komponen [not null]
  bobot numeric(5,2) [not null]
  nilai_minimal_lulus numeric(5,2) [not null, default: 60.00]
  is_wajib boolean [not null, default: true]

  created_at timestamptz [not null, default: `now()`]

  indexes {
    (blok_id, nama_komponen) [unique]
    blok_id
  }

  Note: '''
    Bobot seluruh komponen per blok harus berjumlah 100%.
    OSCE menggunakan nilai_minimal_lulus minimal 70.
    Total bobot divalidasi melalui service dan transaksi.
    Nilai dan bobot harus berada dalam rentang 0-100.
  '''
}

// =====================================================
// 6. PENUGASAN DOSEN
// =====================================================

Table blok_dosen {
  blok_id uuid [not null, ref: > blok.id]
  dosen_id uuid [not null, ref: > dosen.id]
  tahun_akademik_id uuid [not null, ref: > tahun_akademik.id]

  created_at timestamptz [not null, default: `now()`]

  indexes {
    (blok_id, dosen_id, tahun_akademik_id) [pk]
    (dosen_id, tahun_akademik_id)
  }

  Note: '''
    Menentukan dosen yang berhak menginput nilai
    pada blok dan tahun akademik tertentu.
  '''
}

// =====================================================
// 7. KRS BLOK / REGISTRASI BLOK
// =====================================================

Table krs_blok {
  id uuid [pk, default: `gen_random_uuid()`]

  mahasiswa_id uuid [not null, ref: > mahasiswa.id]
  blok_id uuid [not null, ref: > blok.id]
  tahun_akademik_id uuid [not null, ref: > tahun_akademik.id]

  semester_ambil int [not null]
  attempt_ke int [not null, default: 1]

  nilai_akhir numeric(5,2)
  nilai_huruf varchar(2)
  status status_kelulusan [not null, default: 'BELUM_DINILAI']

  is_locked boolean [not null, default: false]
  version int [not null, default: 1]

  created_at timestamptz [not null, default: `now()`]
  updated_at timestamptz [not null, default: `now()`]

  indexes {
    (mahasiswa_id, blok_id, attempt_ke) [unique]
    (mahasiswa_id, semester_ambil, tahun_akademik_id)
    (blok_id, tahun_akademik_id)
    (mahasiswa_id, status)
  }

  Note: '''
    attempt_ke menyimpan riwayat pengambilan blok.
    Pengambilan ulang hanya diizinkan jika percobaan
    sebelumnya berstatus TIDAK_LULUS.

    Maksimal 24 SKS per semester divalidasi di service.
    Mahasiswa cuti, lulus, dan dropout tidak boleh registrasi.
    version digunakan untuk optimistic locking.

    Pengecekan registrasi ulang harus dilakukan secara
    transaksional agar tidak terjadi registrasi bersamaan
    yang melanggar aturan bisnis.
  '''
}

// =====================================================
// 8. NILAI KOMPONEN & REMEDIAL
// =====================================================

Table nilai_komponen {
  id uuid [pk, default: `gen_random_uuid()`]

  krs_blok_id uuid [not null, ref: > krs_blok.id]
  blok_komponen_id uuid [not null, ref: > blok_komponen.id]

  nilai_awal numeric(5,2)
  nilai_remedial numeric(5,2)
  nilai_efektif numeric(5,2)

  version int [not null, default: 1]

  created_at timestamptz [not null, default: `now()`]
  updated_at timestamptz [not null, default: `now()`]

  indexes {
    (krs_blok_id, blok_komponen_id) [unique]
    blok_komponen_id
  }

  Note: '''
    Satu baris menyimpan nilai awal dan maksimal satu nilai remedial.

    nilai_efektif:
    - Tanpa remedial: nilai_awal.
    - Dengan remedial: LEAST(nilai_remedial, 70).

    Remedial hanya boleh diinput jika nilai awal
    di bawah nilai_minimal_lulus komponen.

    Validasi bahwa blok_komponen_id berasal dari blok
    yang sama dengan krs_blok dilakukan di service
    atau database trigger.
  '''
}

// =====================================================
// 9. AUDIT LOG PERUBAHAN NILAI
// =====================================================

Table audit_log_nilai {
  id uuid [pk, default: `gen_random_uuid()`]

  nilai_komponen_id uuid [not null, ref: > nilai_komponen.id]
  diubah_oleh uuid [not null, ref: > users.id]

  jenis_perubahan jenis_perubahan_nilai [not null]

  nilai_lama numeric(5,2)
  nilai_baru numeric(5,2) [not null]

  alasan text

  created_at timestamptz [not null, default: `now()`]

  indexes {
    nilai_komponen_id
    diubah_oleh
    created_at
  }

  Note: '''
    Setiap perubahan nilai wajib dicatat.
    Admin wajib memberikan alasan ketika mengubah
    nilai yang sudah dikunci.

    Perubahan nilai dan pencatatan audit log
    harus dilakukan dalam satu transaksi.

    Log bersifat append-only dan tidak boleh
    diubah atau dihapus melalui aplikasi biasa.
  '''
}

// =====================================================
// 10. KONVERSI NILAI AKADEMIK
// =====================================================

Table konversi_nilai {
  id uuid [pk, default: `gen_random_uuid()`]

  nilai_huruf varchar(2) [not null, unique]
  nilai_minimum numeric(5,2) [not null, unique]
  bobot_ipk numeric(3,2) [not null]

  created_at timestamptz [not null, default: `now()`]

  Note: '''
    Menyimpan konfigurasi konversi nilai huruf ke bobot IPK.

    Batas nilai minimum mengikuti dokumen tes:
    A  >= 80
    B+ >= 75
    B  >= 70
    C+ >= 65
    C  >= 60
    D  >= 50
    E  <  50

    Bobot IPK setiap nilai huruf harus ditentukan
    berdasarkan asumsi yang didokumentasikan,
    karena dokumen tes tidak menentukan konversinya.
  '''
}

// =====================================================
// 11. LEVEL 4A - MASTER ROTASI KOAS
// =====================================================

Table rumah_sakit {
  id uuid [pk, default: `gen_random_uuid()`]
  kode varchar(20) [not null, unique]
  nama varchar(150) [not null]
  kota varchar(100) [not null]

  created_at timestamptz [not null, default: `now()`]
}

Table departemen_klinik {
  id uuid [pk, default: `gen_random_uuid()`]
  kode varchar(20) [not null, unique]
  nama varchar(100) [not null]
  durasi_minggu int [not null]
  wajib boolean [not null, default: true]

  created_at timestamptz [not null, default: `now()`]

  Note: 'Contoh: Penyakit Dalam, Bedah, Anak, Obgyn.'
}

Table periode_rotasi {
  id uuid [pk, default: `gen_random_uuid()`]
  nama_periode varchar(50) [not null]

  tanggal_mulai date [not null]
  tanggal_selesai date [not null]

  created_at timestamptz [not null, default: `now()`]

  Note: 'Periode pelaksanaan rotasi klinik.'
}

// =====================================================
// 12. KAPASITAS ROTASI PER RUMAH SAKIT
// =====================================================

Table kapasitas_rotasi {
  id uuid [pk, default: `gen_random_uuid()`]

  departemen_id uuid [not null, ref: > departemen_klinik.id]
  rumah_sakit_id uuid [not null, ref: > rumah_sakit.id]
  periode_id uuid [not null, ref: > periode_rotasi.id]

  kuota int [not null]

  created_at timestamptz [not null, default: `now()`]

  indexes {
    (departemen_id, rumah_sakit_id, periode_id) [unique]
    periode_id
  }

  Note: '''
    Kuota mahasiswa untuk kombinasi departemen,
    rumah sakit, dan periode tertentu.
  '''
}

// =====================================================
// 13. JADWAL ROTASI KOAS
// =====================================================

Table jadwal_rotasi_koas {
  id uuid [pk, default: `gen_random_uuid()`]

  mahasiswa_id uuid [not null, ref: > mahasiswa.id]
  departemen_id uuid [not null, ref: > departemen_klinik.id]
  rumah_sakit_id uuid [not null, ref: > rumah_sakit.id]
  periode_id uuid [not null, ref: > periode_rotasi.id]

  created_at timestamptz [not null, default: `now()`]

  indexes {
    (mahasiswa_id, departemen_id) [unique]
    (mahasiswa_id, periode_id) [unique]
    (departemen_id, rumah_sakit_id, periode_id)
  }

  Note: '''
    Setiap mahasiswa menjalani departemen wajib tepat satu kali.
    Satu mahasiswa hanya boleh memiliki satu jadwal
    pada satu periode rotasi.

    Kuota dan konflik rentang tanggal divalidasi
    secara transaksional oleh service.
  '''
}
```

---

## 7. Checklist Progres Implementasi

### Fase Persiapan & Desain
- [x] **Inisialisasi Standar Workspace:** `AGENTS.md`, 5 modular Agent Skills (`.agent/skills/`), dan `docs/AI-USAGE-LOG.md`.
- [x] **Fase 1 — Requirement Analysis:** Pemetaan 18 tabel DBML, matriks aturan bisnis kritis, dan identifikasi ambiguitas/asumsi di `docs/REQUIREMENT-ANALYSIS.md`.
- [x] **Fase 2 — System Design & Fondasi Monorepo:**
  - [x] Struktur monorepo `/backend` (Go Clean Architecture) dan `/frontend` (React + TS + Vite + TanStack Query).
  - [x] Migrasi PostgreSQL versioned (`000001_init_schema.{up,down}.sql`) & seed data (`001_seed_data.sql`).
  - [x] Infrastruktur Docker (`docker-compose.yml`, `.env.example`, `Dockerfile` backend & frontend).
  - [x] Dokumentasi `docs/ARSITEKTUR.md`, `docs/ERD.md`, dan `docs/API.md`.
  - [x] Verifikasi build frontend (`tsc -b && vite build`), migrasi + seed (`19` tabel di schema `public`), dan endpoint `/api/v1/health` via Docker Compose.

### Fase Implementasi Fitur (Lanjutan)
- [x] **Level 1 — Fondasi & Master Data:** CRUD Mahasiswa (validasi NIM), Dosen, Tahun Akademik, Blok + Komponen (total bobot 100%, OSCE $\ge 70$), Prasyarat Blok (anti-siklus), & UI Level 1.
- [x] **Level 2 — Autentikasi, RBAC, & KRS Blok:** Login/Refresh/Logout (JWT + SHA-256 `refresh_tokens`), RBAC middleware, KRS Blok transaksional (aktif, prasyarat `LULUS`, ulang hanya `TIDAK_LULUS`, maks 24 SKS), UI Login/KRS, & min. 8 unit test Go.
- [x] **Level 3 — Penilaian, Remedial, Audit Log, & Transkrip:** Input nilai/remedial (cap 70), kalkulasi kelulusan blok (OSCE $\ge 70$), lock & `ADMIN_OVERRIDE` + `audit_log_nilai`, IPS/IPK + ekspor CSV/PDF, UI Dosen/Mahasiswa, & unit test Go.
- [ ] **Level 4A — Penjadwalan Rotasi Koas:** Master RS/Departemen/Periode/Kapasitas, generator Backtracking CSP (MRV + LCV) + rollback `422`, UI jadwal koas, & unit test Go.
