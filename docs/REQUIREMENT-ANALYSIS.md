# Fase 1: Analisis Kebutuhan Teknis (`siakad_kedokteran`)

Dokumen ini merangkum hasil analisis kebutuhan teknis berdasarkan [SPEC.md](../SPEC.md) (termasuk skema DBML `siakad_kedokteran`) dan [DESIGN.md](../DESIGN.md) sebelum memasuki tahap implementasi kode.

---

## 1. Pemetaan Entitas & Relasi (18 Tabel, 5 Enum)

Seluruh kebutuhan fungsional Level 1 s.d. Level 4 Jalur A telah terakomodasi oleh skema DBML:

| Level | Entitas (Tabel DBML) | Relasi & Peran Utama | Kesesuaian & Catatan Verifikasi |
| :--- | :--- | :--- | :--- |
| **Level 1** *(Master Data & Kurikulum)* | `mahasiswa`, `dosen`, `tahun_akademik`, `blok`, `blok_prasyarat`, `blok_komponen` | - `mahasiswa.user_id` & `dosen.user_id` $\rightarrow$ `users.id` (`1:1`, nullable)<br>- `blok_prasyarat` (`M:N` self-ref ke `blok`)<br>- `blok_komponen` (`1:N` dari `blok`, unik per `(blok_id, nama_komponen)`) | **Sesuai.** Mendukung profil mahasiswa/dosen sebelum akun login dibuat, multi-komponen per blok, serta prasyarat blok. Validasi siklus prasyarat & total bobot `100%` ditangani di *service layer* + transaksi. |
| **Level 2** *(Auth, RBAC, & KRS Blok)* | `users`, `refresh_tokens`, `blok_dosen`, `krs_blok` | - `refresh_tokens.user_id` $\rightarrow$ `users.id`<br>- `blok_dosen` (`M:N` `blok`–`dosen`–`tahun_akademik`)<br>- `krs_blok` (`mahasiswa`, `blok`, `tahun_akademik`), unik `(mahasiswa_id, blok_id, attempt_ke)` | **Sesuai.** `refresh_tokens` menyimpan `token_hash` + `revoked` + `expires_at`. `krs_blok` menyimpan `attempt_ke` (riwayat mengulang), `is_locked`, dan `version` untuk *optimistic locking*. |
| **Level 3** *(Penilaian, Remedial, Audit, Transkrip)* | `nilai_komponen`, `audit_log_nilai`, `konversi_nilai` | - `nilai_komponen` (`1:1` per `(krs_blok_id, blok_komponen_id)`), punya `version`<br>- `audit_log_nilai.nilai_komponen_id` $\rightarrow$ `nilai_komponen.id`, `diubah_oleh` $\rightarrow$ `users.id`<br>- `konversi_nilai` (tabel referensi huruf $\leftrightarrow$ bobot IPK) | **Sesuai.** Satu baris `nilai_komponen` menyimpan `nilai_awal`, maksimal satu `nilai_remedial`, dan `nilai_efektif`. `audit_log_nilai` mendukung pencatatan `INPUT_NILAI`, `UPDATE_NILAI`, `INPUT_REMEDIAL`, dan `ADMIN_OVERRIDE` + `alasan`. |
| **Level 4A** *(Rotasi Koas)* | `rumah_sakit`, `departemen_klinik`, `periode_rotasi`, `kapasitas_rotasi`, `jadwal_rotasi_koas` | - `kapasitas_rotasi` (`departemen_id`, `rumah_sakit_id`, `periode_id`) unik + `kuota`<br>- `jadwal_rotasi_koas` unik `(mahasiswa_id, departemen_id)` dan `(mahasiswa_id, periode_id)` | **Sesuai.** Unique index langsung mengunci aturan "1 departemen tepat 1x per mahasiswa" dan "1 jadwal per periode per mahasiswa". Pengecekan kuota RS dan *overlapping dates* antar periode dilakukan transaksional di service. |

---

## 2. Matriks Aturan Bisnis Kritis

| Domain | Aturan Bisnis Wajib | Penegakan (DB vs Service) |
| :--- | :--- | :--- |
| **Master Data** | - **NIM:** Unik, format `A12.2024.00001` (`^A12\.\d{4}\.\d{5}$` di `SPEC.md`).<br>- **Komponen Blok:** Total `bobot` seluruh komponen dalam 1 blok **harus tepat `100.00`**, rentang `0–100`.<br>- **OSCE:** `nilai_minimal_lulus >= 70.00` (non-OSCE default `60.00`), unik `(blok_id, nama_komponen)`.<br>- **Prasyarat:** `blok_id <> prasyarat_blok_id` dan bebas siklus (*acyclic*). | - **DB:** `UNIQUE`, `CHECK` (regex NIM, `0..100`, `sks > 0`, `blok_id <> prasyarat_blok_id`).<br>- **Service (Tx):** Validasi total bobot `= 100.00`, batas minimal OSCE `>= 70`, deteksi siklus graf prasyarat. |
| **KRS Blok** | - **Status Mahasiswa:** Hanya `aktif` yang boleh registrasi (`cuti`, `lulus`, `dropout` $\rightarrow$ `400`).<br>- **Prasyarat:** Seluruh `prasyarat_blok_id` harus punya record `krs_blok.status = 'LULUS'`.<br>- **Ambil Ulang:** Ditolak jika ada attempt `BELUM_DINILAI` atau `LULUS`; diizinkan hanya jika attempt terakhir `TIDAK_LULUS` (`attempt_ke + 1`).<br>- **Batas SKS:** Total `blok.sks` pada `(mahasiswa_id, semester_ambil, tahun_akademik_id)` $\le 24$. | - **DB:** `UNIQUE(mahasiswa_id, blok_id, attempt_ke)`.<br>- **Service (Tx):** Seluruh 4 pengecekan dijalankan atomik dalam satu transaksi DB untuk mencegah *race condition* registrasi ganda. |
| **Penilaian, Remedial & Kelulusan** | - **Nilai Akhir:** $\sum (\text{nilai\_efektif}_i \times \text{bobot}_i / 100)$.<br>- **Kelulusan:** `LULUS` **hanya jika** semua komponen `is_wajib = true` sudah dinilai, `nilai_akhir >= 60.00`, **DAN** setiap komponen wajib memenuhi `nilai_efektif >= nilai_minimal_lulus` (`OSCE >= 70.00`). Gagal 1 komponen = `TIDAK_LULUS` walau rata-rata $\ge 80$.<br>- **Remedial:** Maksimal 1x per komponen, hanya jika `nilai_awal < nilai_minimal_lulus`; `nilai_efektif = min(nilai_remedial, 70.00)`.<br>- **Lock & Audit:** `is_locked = true` menolak `dosen` (`403`); `admin_akademik` wajib isi `alasan` (`ADMIN_OVERRIDE`). Setiap perubahan wajib insert `audit_log_nilai` (append-only) dalam transaksi yang sama. | - **DB:** `CHECK (0..100)`, kolom `version` untuk *optimistic locking* (`409 Conflict`).<br>- **Service (Tx):** Kalkulasi `nilai_efektif`, `nilai_akhir`, `status`, `nilai_huruf`, pengecekan `blok_dosen`, lock check, dan insert `audit_log_nilai` dalam 1 transaksi. |
| **Rotasi Koas (Level 4A)** | - Mahasiswa target (status `aktif` pada angkatan terpilih) wajib masuk ke seluruh departemen `wajib = true` tepat 1x.<br>- Maksimal 1 penempatan per periode dan tidak ada rentang tanggal periode yang tumpang tindih.<br>- Jumlah peserta per `(departemen_id, rumah_sakit_id, periode_id)` $\le$ `kapasitas_rotasi.kuota`.<br>- Jika *infeasible*, rollback penuh dan kembalikan `422 Unprocessable Entity` + rincian diagnostik. | - **DB:** `UNIQUE(mahasiswa_id, departemen_id)`, `UNIQUE(mahasiswa_id, periode_id)`, `CHECK (kuota >= 0)`.<br>- **Service (Tx):** Algoritma *Backtracking CSP* + heuristik **MRV** & **LCV** + *forward checking* kuota & overlap tanggal dalam 1 transaksi. |

---

## 3. Identifikasi Ambiguitas & Asumsi Resmi (Untuk Dicantumkan di `README.md`)

1. **Skala Bobot IPK Nilai Huruf (`konversi_nilai`)**
   - *Ambiguitas:* Brief menetapkan batas nilai (`A >= 80`, `B+ >= 75`, `B >= 70`, `C+ >= 65`, `C >= 60`, `D >= 50`, `E < 50`), tetapi tidak menyebutkan bobot IPK.
   - *Asumsi Resmi:* `A = 4.00`, `B+ = 3.50`, `B = 3.00`, `C+ = 2.50`, `C = 2.00`, `D = 1.00`, `E = 0.00` (skala standar 4.00 perguruan tinggi Indonesia).
2. **Perhitungan IPS vs IPK & Nilai Huruf Saat Tidak Lulus Komponen**
   - *Ambiguitas:* Bagaimana perlakuan blok yang diulang terhadap IPK, dan nilai huruf apa yang disimpan jika rata-rata $\ge 80$ namun gagal OSCE.
   - *Asumsi Resmi:* **IPS** dihitung dari seluruh blok final pada semester & tahun akademik terkait; **IPK** hanya mengambil `attempt_ke` tertinggi (terakhir) per `blok_id`. Untuk blok yang gagal komponen wajib, `status` tetap `TIDAK_LULUS` dan `nilai_akhir` + `nilai_huruf` tetap dihitung sesuai rentang untuk transparansi transkrip.
3. **Aktivasi Akun Login Mahasiswa & Dosen Baru**
   - *Ambiguitas:* `mahasiswa.user_id` dan `dosen.user_id` nullable di DBML, namun belum dirinci cara akun login dibuat.
   - *Asumsi Resmi:* `admin_akademik` dapat membuat profil mahasiswa/dosen terlebih dahulu, lalu membuat/menautkan akun `users` (dengan opsi pembuatan akun otomatis atau endpoint aktivasi oleh admin) serta tersedia *seed data* akun default untuk setiap role pada environment lokal.
4. **Alur Penguncian Nilai (`krs_blok.is_locked`)**
   - *Ambiguitas:* Kapan nilai dikunci dari perubahan dosen.
   - *Asumsi Resmi:* `admin_akademik` mengunci nilai per `krs_blok` melalui endpoint `POST /api/v1/nilai/:krsBlokId/lock` setelah masa penilaian selesai; setelah `is_locked = true`, hanya `admin_akademik` yang dapat mengubah nilai via `ADMIN_OVERRIDE` dengan `alasan` wajib.
5. **Kelayakan Mahasiswa Koas & Algoritma Penjadwalan (Level 4A)**
   - *Ambiguitas:* Kriteria mahasiswa koas dan metode penjadwalan otomatis.
   - *Asumsi Resmi:* Target penjadwalan adalah mahasiswa berstatus `aktif` pada `angkatan` yang dipilih di payload. Penjadwalan menggunakan **Backtracking CSP dengan heuristik MRV & LCV**; jika kombinasi kuota/periode tidak mencukupi, transaksi di-rollback total (`422`).
6. **Sinkronisasi Regex NIM & Cakupan `DESIGN.md` untuk Level 4A**
   - *Catatan Konsistensi:* `SPEC.md` mendefinisikan NIM `^A12\.\d{4}\.\d{5}$` (diselaraskan pada validasi backend & constraint DB). Sementara itu, `DESIGN.md` belum merinci halaman Rotasi Koas secara spesifik, sehingga UI Level 4A akan mengikuti standar umum `DESIGN.md` (warna UDINUS `#234B87`/`#F2C65C`, card, tabel, badge status, dan 3 state eksplisit).
