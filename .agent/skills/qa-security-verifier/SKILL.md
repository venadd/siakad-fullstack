---
name: qa-security-verifier
description: Verifikasi keamanan RBAC, kepemilikan data backend, dan panduan penulisan table-driven unit test Go untuk edge case domain Kedokteran. Gunakan saat menulis unit/integration test, middleware auth, atau melakukan audit kode.
---

# QA & Security Verifier

## 1. Penegakan RBAC & Kepemilikan Data (Backend)
Middleware autentikasi dan service layer wajib menegakkan batas akses berikut (jangan hanya mengandalkan UI):
- **`mahasiswa`:** Hanya boleh mengakses/mengubah profil, KRS Blok, nilai, dan transkrip/ekspor milik `mahasiswa_id` yang tertaut ke `user_id` pada JWT-nya (`403 Forbidden` jika mengakses milik mahasiswa lain).
- **`dosen`:** Hanya boleh melihat peserta dan menginput/mengubah nilai untuk kombinasi `(blok_id, tahun_akademik_id)` yang terdaftar atas `dosen_id`-nya di tabel `blok_dosen`. Tidak boleh mengubah nilai jika `krs_blok.is_locked = true`.
- **`admin_akademik`:** Akses penuh ke master data, penugasan `blok_dosen`, penguncian nilai, `ADMIN_OVERRIDE` (wajib `alasan`), dan generator rotasi koas.

## 2. Table-Driven Unit Test Wajib di Go
Setiap perubahan logika bisnis di `service/` wajib disertai atau diverifikasi dengan **table-driven unit test** (`[]struct{ name string; ... }`) yang mencakup happy path dan seluruh edge case kritis:
1. **Penilaian & Kelulusan:**
   - Rata-rata `nilai_akhir >= 80` namun komponen `OSCE < 70` (misal `68`) -> status wajib `TIDAK_LULUS`.
   - Nilai remedial `85` -> `nilai_efektif` terpotong maksimal `70.00`.
   - Penolakan remedial ke-2 pada komponen yang sama, atau remedial saat `nilai_awal >= nilai_minimal_lulus`.
   - Override nilai pada `krs_blok.is_locked = true`: ditolak untuk `dosen` (`403`), ditolak untuk `admin_akademik` tanpa `alasan` (`400`), sukses dengan `alasan` dan tercatat di `audit_log_nilai`.
2. **KRS Blok:**
   - Mahasiswa status `cuti`, `lulus`, atau `dropout` -> ditolak (`400`).
   - Total SKS semester melebihi `24` -> ditolak (`400`).
   - Salah satu `blok_prasyarat` belum `LULUS` -> ditolak (`400`).
   - Pengambilan ulang blok yang sudah `LULUS` -> ditolak (`400`); blok `TIDAK_LULUS` -> sukses dengan `attempt_ke = 2`.
3. **IPK & Rotasi Koas:**
   - Perhitungan IPK berbobot SKS hanya mengambil attempt terakhir per blok.
   - Penjadwalan koas mengembalikan `422` + rollback saat kuota tidak mencukupi.
