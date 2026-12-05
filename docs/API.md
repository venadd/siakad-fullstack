# Spesifikasi REST API (`siakad_kedokteran`)

Base URL: `/api/v1`  
Format Respons Standar:
```json
{
  "success": true,
  "data": {}
}
```
Format Error:
```json
{
  "success": false,
  "error": "pesan error yang jelas"
}
```

## Kode Status HTTP
- `200 OK` / `201 Created`: Operasi berhasil.
- `400 Bad Request`: Format tidak valid atau pelanggaran aturan bisnis (misal SKS > 24, prasyarat belum lulus, status cuti).
- `401 Unauthorized`: Token tidak ada, tidak valid, atau kedaluwarsa.
- `403 Forbidden`: Role tidak berhak, mengakses data milik user lain, atau nilai sudah dikunci (`is_locked = true`).
- `404 Not Found`: Resource tidak ditemukan.
- `409 Conflict`: Duplikasi unique key (NIM/email/kode) atau bentrok *optimistic locking* (`version`).
- `422 Unprocessable Entity`: Penjadwalan rotasi koas tidak menemukan solusi (*infeasible*).

---

## 1. System & Autentikasi

| Method | Endpoint | Role | Deskripsi | Payload / Query |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/health` | Public | Cek status API & PostgreSQL | - |
| `POST` | `/auth/login` | Public | Login & dapatkan access + refresh token | `{ "email": "...", "password": "..." }` |
| `POST` | `/auth/refresh` | Public | Rotasi access token via refresh token | `{ "refresh_token": "..." }` |
| `POST` | `/auth/logout` | Authenticated | Revoke refresh token | `{ "refresh_token": "..." }` |

---

## 2. Master Data (Level 1)

| Method | Endpoint | Role | Deskripsi | Payload / Query |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/mahasiswa` | `admin_akademik` | List mahasiswa | `?page=1&limit=20&search=&status=&angkatan=` |
| `POST` | `/mahasiswa` | `admin_akademik` | Tambah mahasiswa (validasi NIM `^A12\.\d{4}\.\d{5}$`) | `{ "nim", "nama", "email", "angkatan", "status" }` |
| `GET` | `/mahasiswa/:id` | `admin_akademik`, `mahasiswa` (self) | Detail mahasiswa | - |
| `PUT` | `/mahasiswa/:id` | `admin_akademik` | Update data mahasiswa | `{ "nama", "email", "angkatan", "status" }` |
| `DELETE` | `/mahasiswa/:id` | `admin_akademik` | Hapus mahasiswa | - |
| `GET` | `/dosen` | `admin_akademik` | List dosen | `?page=1&limit=20&search=` |
| `POST` | `/dosen` | `admin_akademik` | Tambah dosen | `{ "nip", "nama", "email" }` |
| `GET` | `/tahun-akademik` | Authenticated | List tahun akademik | `?is_aktif=true` |
| `POST` | `/tahun-akademik` | `admin_akademik` | Tambah tahun akademik | `{ "kode", "tahun_mulai", "tahun_selesai", "semester", "tanggal_mulai", "tanggal_selesai", "is_aktif" }` |
| `GET` | `/blok` | Authenticated | List blok beserta komponen & prasyarat | `?page=1&limit=20&search=&semester=` |
| `POST` | `/blok` | `admin_akademik` | Buat blok + komponen (total bobot = 100, OSCE >= 70) | `{ "kode", "nama", "sks", "semester", "prasyarat_ids": [], "komponen": [...] }` |
| `PUT` | `/blok/:id` | `admin_akademik` | Update blok, komponen, & prasyarat (anti-siklus) | Sama seperti `POST /blok` |
| `DELETE` | `/blok/:id` | `admin_akademik` | Hapus blok | - |
| `POST` | `/blok/:id/dosen` | `admin_akademik` | Tugaskan dosen pengampu blok | `{ "dosen_id", "tahun_akademik_id" }` |

---

## 3. KRS Blok (Level 2)

| Method | Endpoint | Role | Deskripsi | Payload / Query |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/krs` | `mahasiswa` (self), `admin_akademik` | Lihat KRS & blok tersedia | `?mahasiswa_id=&tahun_akademik_id=&semester_ambil=` |
| `POST` | `/krs` | `mahasiswa` (self), `admin_akademik` | Registrasi blok (cek `aktif`, prasyarat `LULUS`, ulang hanya `TIDAK_LULUS`, SKS <= 24) | `{ "mahasiswa_id", "blok_id", "tahun_akademik_id", "semester_ambil" }` |

---

## 4. Penilaian, Remedial, Audit Log, & Transkrip (Level 3)

| Method | Endpoint | Role | Deskripsi | Payload / Query |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/dosen/blok/:blokId/peserta` | `dosen` (assigned), `admin_akademik` | Daftar peserta blok & nilai komponen | `?tahun_akademik_id=` |
| `PUT` | `/nilai/:krsBlokId` | `dosen` (assigned), `admin_akademik` | Input/update nilai awal atau remedial + auto hitung kelulusan + audit log | `{ "blok_komponen_id", "tipe": "awal|remedial", "nilai": 0..100, "version": 1, "alasan": "wajib jika override" }` |
| `POST` | `/nilai/:krsBlokId/lock` | `admin_akademik` | Kunci nilai blok (`is_locked = true`) | `{ "version": 1 }` |
| `GET` | `/nilai/:krsBlokId/audit-logs` | `admin_akademik`, `dosen` (assigned) | Riwayat audit perubahan nilai (read-only) | - |
| `GET` | `/transkrip/:mahasiswaId` | `mahasiswa` (self), `admin_akademik` | Transkrip lengkap, IPS per semester, dan IPK | - |
| `GET` | `/transkrip/:mahasiswaId/export` | `mahasiswa` (self), `admin_akademik` | Ekspor transkrip akademik | `?format=csv` atau `?format=pdf` |

---

## 5. Rotasi Koas (Level 4 Jalur A)

| Method | Endpoint | Role | Deskripsi | Payload / Query |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/koas/master` | Authenticated | List rumah sakit, departemen klinik, periode, & kapasitas | - |
| `POST` | `/koas/jadwal/generate` | `admin_akademik` | Generate jadwal rotasi otomatis (Backtracking CSP MRV+LCV) | `{ "angkatan": 2022, "periode_ids": ["..."] }` |
| `GET` | `/koas/jadwal` | Authenticated (`mahasiswa` self/umum sesuai filter) | Lihat jadwal rotasi koas | `?angkatan=&mahasiswa_id=&rumah_sakit_id=&periode_id=` |
