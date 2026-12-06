# Dokumentasi REST API (`siakad_kedokteran`)

**Base URL:** `http://localhost:8080/api/v1`

## Header Autentikasi & Format Respons

Semua endpoint terproteksi mewajibkan header:
```http
Authorization: Bearer <access_token>
Content-Type: application/json
```

**Format Respons Sukses:**
```json
{
  "success": true,
  "data": {}
}
```

**Format Respons Error:**
```json
{
  "success": false,
  "error": "pesan error yang menjelaskan penyebab kegagalan"
}
```

## Kode Status HTTP & Error
| Status | Arti | Contoh Kondisi |
| :--- | :--- | :--- |
| `200 OK` | Permintaan berhasil | `GET`, `PUT`, `DELETE`, `POST /auth/login` |
| `201 Created` | Resource berhasil dibuat | `POST /mahasiswa`, `POST /blok`, `POST /krs`, `POST /koas/jadwal/generate` |
| `400 Bad Request` | Input tidak valid / aturan bisnis dilanggar | Format NIM salah, bobot != 100%, SKS > 24, prasyarat belum lulus, override tanpa alasan |
| `401 Unauthorized` | Autentikasi gagal | Token tidak ada, kedaluwarsa, atau refresh token sudah dicabut |
| `403 Forbidden` | Tidak berhak (RBAC / IDOR / Lock) | Mahasiswa akses transkrip NIM lain, dosen menilai blok bukan ampuannya, atau nilai terkunci |
| `404 Not Found` | Data tidak ditemukan | ID mahasiswa/blok/KRS tidak ada |
| `409 Conflict` | Duplikasi atau konflik concurrency | NIM/email/kode duplikat, atau `version` *optimistic locking* tidak cocok |
| `422 Unprocessable Entity` | Jadwal koas tidak ditemukan (*infeasible*) | Kuota RS kurang, jumlah periode < departemen wajib, atau tanggal periode tumpang tindih |

---

## 1. System & Autentikasi

| Method | Endpoint | Role | Deskripsi |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | Public | Cek konektivitas API & PostgreSQL |
| `POST` | `/auth/login` | Public | Autentikasi email + password (`bcrypt`), kembalikan JWT & refresh token |
| `POST` | `/auth/refresh` | Public | Rotasi refresh token (validasi hash SHA-256, cabut token lama, terbitkan pasangan baru) |
| `POST` | `/auth/logout` | Public / Authenticated | Menandai `refresh_tokens.revoked = true` |
| `GET` | `/auth/me` | Authenticated | Mengambil profil pengguna aktif dari JWT |

**Contoh Request & Response `POST /auth/login`:**
```json
// Request
{
  "email": "dosen.fk@fk.dinus.ac.id",
  "password": "Password123!"
}

// Response 200 OK
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "8pZ2...",
    "expires_in_seconds": 900,
    "user": {
      "id": "11111111-1111-1111-1111-111111111102",
      "email": "dosen.fk@fk.dinus.ac.id",
      "role": "dosen",
      "dosen_id": "22222222-2222-2222-2222-222222222201",
      "nama": "dr. Hendra Wijaya, Sp.PD"
    }
  }
}
```

---

## 2. Master Data (Level 1)

| Method | Endpoint | Role | Deskripsi | Query / Payload |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/mahasiswa` | `admin_akademik` | Daftar mahasiswa paginasi | `?page=1&limit=10&search=&status=&angkatan=` |
| `POST` | `/mahasiswa` | `admin_akademik` | Tambah mahasiswa (`^[A-Z][0-9]{2}\.[0-9]{4}\.[0-9]{5}$`) | `{ "nim", "nama", "email", "angkatan", "status" }` |
| `GET` | `/mahasiswa/:id` | `admin_akademik`, `mahasiswa` (self) | Detail mahasiswa (`403` jika milik orang lain) | - |
| `PUT` | `/mahasiswa/:id` | `admin_akademik` | Ubah data mahasiswa | `{ "nim", "nama", "email", "angkatan", "status" }` |
| `DELETE` | `/mahasiswa/:id` | `admin_akademik` | Hapus mahasiswa | - |
| `GET/POST/PUT/DELETE` | `/dosen`, `/dosen/:id` | `admin_akademik` | CRUD Dosen | `{ "nip", "nama", "email" }` |
| `GET` | `/tahun-akademik`, `/tahun-akademik/:id` | Authenticated | Lihat tahun akademik | `?is_aktif=true` |
| `POST/PUT/DELETE` | `/tahun-akademik`, `/tahun-akademik/:id` | `admin_akademik` | Kelola tahun akademik | `{ "kode", "tahun_mulai", "tahun_selesai", "semester", "tanggal_mulai", "tanggal_selesai", "is_aktif" }` |
| `GET` | `/blok`, `/blok/:id` | Authenticated | Daftar blok, komponen, & prasyarat | `?page=1&limit=10&search=&semester=` |
| `POST/PUT/DELETE` | `/blok`, `/blok/:id` | `admin_akademik` | Kelola blok (total bobot = `100`, `OSCE >= 70`, anti-siklus) | Lihat contoh di bawah |
| `POST` | `/blok/:id/dosen` | `admin_akademik` | Tugaskan dosen ke blok | `{ "dosen_id", "tahun_akademik_id" }` |
| `GET` | `/blok-dosen` | `admin_akademik`, `dosen` (self) | Daftar penugasan blok dosen | `?dosen_id=&tahun_akademik_id=` |

**Contoh Request `POST /blok`:**
```json
{
  "kode": "BLK-1.1",
  "nama": "Anatomi & Fisiologi Dasar",
  "sks": 6,
  "semester": 1,
  "prasyarat_ids": [],
  "komponen": [
    { "nama_komponen": "MCQ", "bobot": 40, "nilai_minimal_lulus": 60, "is_wajib": true },
    { "nama_komponen": "PBL", "bobot": 20, "nilai_minimal_lulus": 60, "is_wajib": true },
    { "nama_komponen": "Skills_Lab", "bobot": 15, "nilai_minimal_lulus": 60, "is_wajib": true },
    { "nama_komponen": "OSCE", "bobot": 25, "nilai_minimal_lulus": 70, "is_wajib": true }
  ]
}
```

---

## 3. KRS Blok (Level 2)

| Method | Endpoint | Role | Deskripsi | Query / Payload |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/krs` | `mahasiswa` (self), `admin_akademik` | Daftar KRS mahasiswa | `?mahasiswa_id=&tahun_akademik_id=&semester_ambil=` |
| `GET` | `/krs/overview` | `mahasiswa` (self), `admin_akademik` | Ringkasan SKS + kelayakan semua blok | `?mahasiswa_id=&tahun_akademik_id=&semester_ambil=` |
| `POST` | `/krs` | `mahasiswa` (self), `admin_akademik` | Registrasi blok transaksional | `{ "mahasiswa_id", "blok_id", "tahun_akademik_id", "semester_ambil" }` |

**Contoh Error `400 Bad Request` saat prasyarat belum lulus:**
```json
{
  "success": false,
  "error": "prasyarat blok belum lulus (BLK-1.1): bad request"
}
```

---

## 4. Penilaian, Remedial, Audit Log, & Transkrip (Level 3)

| Method | Endpoint | Role | Deskripsi | Payload |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/dosen/blok/:blokId/peserta` | `dosen` (assigned), `admin_akademik` | Matriks peserta blok & nilai komponen | `?tahun_akademik_id=` |
| `PUT` | `/nilai/:krsBlokId` | `dosen` (assigned), `admin_akademik` | Input/update nilai (`version` wajib saat update; `409` jika stale) | `{ "blok_komponen_id", "tipe": "awal", "nilai": 85, "version": 0 }` |
| `POST` | `/nilai/:krsBlokId/remedial` | `dosen` (assigned), `admin_akademik` | Input remedial (maks 1x, efektif cap `70.00`) | `{ "blok_komponen_id", "nilai": 85, "version": 1 }` |
| `POST` | `/nilai/:krsBlokId/lock` | `admin_akademik` | Mengunci nilai blok (`is_locked = true`) | `{ "version": 1 }` |
| `POST` | `/nilai/:krsBlokId/override` | `admin_akademik` | Override nilai terkunci (wajib `alasan`) | `{ "blok_komponen_id", "tipe": "awal", "nilai": 88, "version": 1, "alasan": "Koreksi berita acara" }` |
| `GET` | `/nilai/:krsBlokId/audit-logs` | `admin_akademik`, `dosen` (assigned) | Riwayat `audit_log_nilai` (read-only) | - |
| `GET` | `/transkrip/:mahasiswaId` | `mahasiswa` (self), `admin_akademik` | Transkrip IPS, IPK, & komponen nilai | - |
| `GET` | `/transkrip/:mahasiswaId/export` | `mahasiswa` (self), `admin_akademik` | Unduh transkrip (`?format=csv` atau `?format=pdf`) | - |

**Contoh Response `PUT /nilai/:krsBlokId` (rata-rata tinggi tetapi `OSCE = 65`):**
```json
{
  "success": true,
  "data": {
    "id": "688dfb33-4c5a-4b29-846f-027c96c8a2e4",
    "nilai_akhir": 83.75,
    "nilai_huruf": "A",
    "status": "TIDAK_LULUS",
    "is_locked": false,
    "version": 2
  }
}
```

---

## 5. Rotasi Koas (Level 4 Jalur A)

| Method | Endpoint | Role | Deskripsi | Payload / Query |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/koas/master` | Authenticated | Daftar RS, departemen, periode, & kuota | - |
| `GET/POST/PUT/DELETE` | `/koas/rumah-sakit`, `/koas/departemen`, `/koas/periode`, `/koas/kapasitas` | Authenticated (`GET`) / `admin_akademik` (`POST/PUT/DELETE`) | Kelola master data & kuota rotasi koas | Lihat skema `level4a.go` |
| `POST` | `/koas/jadwal/generate` *(alias: `/rotasi-koas/generate`)* | `admin_akademik` | Generate jadwal rotasi angkatan (CSP MRV+LCV) | `{ "angkatan": 2022, "periode_ids": ["..."] }` |
| `GET` | `/koas/jadwal` *(alias: `/rotasi-koas/jadwal`)* | Authenticated (`mahasiswa` self-only) | Lihat matriks jadwal rotasi koas | `?angkatan=&mahasiswa_id=&rumah_sakit_id=&periode_id=` |

**Contoh Response `422 Unprocessable Entity` (Infeasible / Rollback penuh):**
```json
{
  "success": false,
  "error": "jumlah periode (2) tidak mencukupi untuk 4 departemen wajib: unprocessable entity"
}
```
