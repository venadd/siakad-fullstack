---
name: medical-domain-rules
description: Aturan bisnis domain Kedokteran untuk KRS Blok, penilaian komponen, remedial, kelulusan, audit log, transkrip/IPK, dan penjadwalan rotasi koas. Gunakan saat menulis atau mengubah logika domain akademik di backend maupun validasi terkait.
---

# Medical Domain Rules (`siakad_kedokteran`)

## 1. KRS Blok (`krs_blok`)
Semua pengecekan berikut wajib berjalan dalam satu transaksi database sebelum insert:
- **Status Mahasiswa:** `mahasiswa.status` wajib `aktif`. Tolak (`400`) jika `cuti`, `lulus`, atau `dropout`.
- **Prasyarat Blok:** Seluruh `prasyarat_blok_id` pada `blok_prasyarat` untuk blok target wajib memiliki record di `krs_blok` milik mahasiswa dengan `status = 'LULUS'`.
- **Pengambilan Ulang (`attempt_ke`):**
  - Belum pernah mengambil `blok_id` -> `attempt_ke = 1`.
  - Ada attempt dengan status `BELUM_DINILAI` atau `LULUS` -> tolak (`400`).
  - Attempt terakhir berstatus `TIDAK_LULUS` -> izinkan dengan `attempt_ke = attempt_terakhir + 1`.
- **Batas SKS:** Total `blok.sks` pada `(mahasiswa_id, semester_ambil, tahun_akademik_id)` ditambah SKS blok baru wajib `<= 24`.

## 2. Penilaian Komponen, Remedial, & Kelulusan
- **Validasi Kepemilikan:** `blok_komponen_id` wajib milik `blok_id` yang sama dengan `krs_blok`. Total `bobot` seluruh komponen dalam satu `blok` wajib tepat `100.00`.
- **Aturan Remedial (`nilai_komponen`):**
  - Maksimal **1 kali** remedial per komponen (`nilai_remedial`). Jika sudah terisi, tolak input remedial kedua (kecuali `ADMIN_OVERRIDE`).
  - Remedial hanya boleh diinput jika `nilai_awal < blok_komponen.nilai_minimal_lulus`.
  - Perhitungan `nilai_efektif`:
    - Tanpa remedial: `nilai_efektif = nilai_awal`
    - Dengan remedial: `nilai_efektif = min(nilai_remedial, 70.00)`
- **Kalkulasi Nilai Akhir & Kelulusan Blok:**
  - `nilai_akhir = SUM(nilai_efektif_i * (bobot_i / 100))`
  - Jika belum semua komponen wajib (`is_wajib = true`) memiliki `nilai_efektif` -> `status = 'BELUM_DINILAI'`.
  - Jika seluruh komponen wajib sudah dinilai, `status = 'LULUS'` **HANYA JIKA** semua syarat terpenuhi:
    1. `nilai_akhir >= 60.00`
    2. Setiap komponen wajib memenuhi `nilai_efektif >= nilai_minimal_lulus` (`OSCE` minimal `70.00`, komponen lain minimal `60.00`).
  - Jika salah satu komponen wajib gagal, `status` wajib `TIDAK_LULUS` berapapun `nilai_akhir`-nya (meskipun `>= 80`).

## 3. Penguncian Nilai & Audit Log (`audit_log_nilai`)
- Jika `krs_blok.is_locked = true`:
  - Tolak perubahan dari `dosen` dengan `403 Forbidden`.
  - Izinkan `admin_akademik` hanya jika `alasan` tidak kosong, catat sebagai `ADMIN_OVERRIDE`.
- Setiap insert/update `nilai_komponen` wajib menyisipkan baris baru ke `audit_log_nilai` (`INPUT_NILAI`, `UPDATE_NILAI`, `INPUT_REMEDIAL`, atau `ADMIN_OVERRIDE`) dalam **transaksi yang sama**.
- `audit_log_nilai` bersifat append-only (tidak boleh ada operasi update/delete).

## 4. Transkrip, IPS/IPK, & Rotasi Koas (Level 4A)
- **Konversi Nilai (`konversi_nilai`):** `A >= 80` (4.00), `B+ >= 75` (3.50), `B >= 70` (3.00), `C+ >= 65` (2.50), `C >= 60` (2.00), `D >= 50` (1.00), `E < 50` (0.00).
- **IPS:** Dihitung dari seluruh blok berstatus final (`LULUS` / `TIDAK_LULUS`) pada `(tahun_akademik_id, semester_ambil)`.
- **IPK:** Dihitung hanya dari **attempt terakhir (`attempt_ke` tertinggi)** per `blok_id` yang sudah berstatus final.
- **Rotasi Koas (`jadwal_rotasi_koas`):** Setiap mahasiswa target wajib dijadwalkan ke seluruh departemen `wajib = true` tepat satu kali, maksimal satu jadwal per `periode_rotasi`, tanpa tumpang tindih tanggal, dan tidak melebihi `kapasitas_rotasi.kuota`. Rollback penuh (`422`) jika infeasible.
