---
name: postgres-schema-guard
description: Penjaga skema PostgreSQL, migrasi SQL, constraint integritas, keamanan query parameterized, dan penyimpanan token hash. Gunakan saat menulis migrasi SQL, seed data, atau query repository PostgreSQL.
---

# PostgreSQL Schema Guard

## 1. Keselarasan Skema DBML (`siakad_kedokteran`)
- Seluruh tabel, enum (`user_role`, `status_mahasiswa`, `jenis_komponen`, `status_kelulusan`, `jenis_perubahan_nilai`), primary key (`uuid DEFAULT gen_random_uuid()`), foreign key, dan unique index wajib mengikuti skema DBML pada `SPEC.md`.
- Setiap file migrasi di `backend/migrations/` wajib berpasangan (`up` dan `down`) dan idempotent/terurut.

## 2. CHECK Constraints Wajib di Migrasi
Sertakan `CHECK` constraint berikut pada level database:
- **Format NIM (`mahasiswa.nim`):** `CHECK (nim ~ '^[A-Z][0-9]{2}\.[0-9]{4}\.[0-9]{5}$')`
- **Rentang Nilai & Bobot (`0..100`):**
  - `blok_komponen`: `CHECK (bobot >= 0 AND bobot <= 100)` dan `CHECK (nilai_minimal_lulus >= 0 AND nilai_minimal_lulus <= 100)`
  - `krs_blok`: `CHECK (nilai_akhir IS NULL OR (nilai_akhir >= 0 AND nilai_akhir <= 100))`
  - `nilai_komponen`: `CHECK (nilai_awal IS NULL OR (nilai_awal >= 0 AND nilai_awal <= 100))`, sama untuk `nilai_remedial` dan `nilai_efektif`.
- **Anti Self-Prerequisite (`blok_prasyarat`):** `CHECK (blok_id <> prasyarat_blok_id)`
- **Validasi Dasar Lain:** `blok.sks > 0`, `tahun_akademik.semester IN (1, 2)`, `kapasitas_rotasi.kuota >= 0`, `periode_rotasi.tanggal_selesai >= tanggal_mulai`.

## 3. Keamanan Query & Token
- **Parameterized Queries:** Seluruh query SQL wajib menggunakan placeholder PostgreSQL (`$1, $2, ...`). Dilarang keras melakukan string concatenation/interpolation untuk nilai input user (mencegah SQL injection).
- **Refresh Token Hashing:** Simpan `refresh_tokens.token_hash` dalam bentuk hash **SHA-256** (hex/base64), jangan pernah menyimpan refresh token plaintext di database.
