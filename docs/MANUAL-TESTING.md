# Panduan Manual Testing (Smoke Test End-to-End)

Dokumen ini melengkapi **automated test** backend (`go test`) dan build check frontend (`tsc -b && vite build`) dengan skenario verifikasi antarmuka web (`http://localhost:5173`) yang dijalankan secara manual menggunakan data seed bawaan.

> **Cakupan & Batasan Uji Manual:** Checklist `MT-01`–`MT-23` bersifat *functional smoke test* pada browser desktop menggunakan data seed bawaan (data yang ditambah/diubah selama uji akan tetap tersimpan di database Docker sampai di-reset via `docker compose down -v`). Pengujian ini **tidak menjamin sistem bebas dari bug sepenuhnya**.

---

## 1. Persiapan Lingkungan Uji

1. Pastikan seluruh layanan berjalan bersih:
   ```powershell
   docker compose up --build -d
   docker compose ps
   ```
2. Verifikasi health backend & akses frontend:
   - **Frontend Web UI:** `http://localhost:5173`
   - **Backend Health Check:** `http://localhost:8080/api/v1/health` (harus mengembalikan HTTP `200`)
3. Gunakan akun demo dari [001_seed_data.sql](../backend/seed/001_seed_data.sql) (password semua akun: **`Password123!`**):
   - **Admin Akademik:** `admin@fk.dinus.ac.id`
   - **Dosen:** `dosen.fk@fk.dinus.ac.id` (`dr. Hendra Wijaya, Sp.PD`, pengampu `BLK-1.1` & `BLK-2.1`)
   - **Mahasiswa Sarjana:** `mahasiswa1@mhs.dinus.ac.id` (`Nadia Kusuma Putri`, `A12.2024.00001`, status `aktif`)
   - **Mahasiswa Koas:** `koas1@mhs.dinus.ac.id` (`Arif Rahman Hakim`, `A12.2022.00001`, angkatan `2022`)

*(Tips: Buka DevTools Browser tab **Console** dan **Network** selama pengujian untuk memastikan tidak ada runtime error JavaScript maupun respons `500 Internal Server Error`.)*

---

## 2. Skenario Pengujian Manual

### Skenario 1 — Autentikasi & Role-Based Route Guard (Level 2)
| ID | Langkah Pengujian | Hasil yang Diharapkan | Status |
| :--- | :--- | :--- | :---: |
| MT-01 | Buka `/login`, masukkan `admin@fk.dinus.ac.id` dengan password salah (`Salah123`). | Muncul pesan error autentikasi yang jelas dan tetap di `/login`. | [x] |
| MT-02 | Login sebagai `mahasiswa1@mhs.dinus.ac.id` (`Password123!`). | Redirect ke `/` (**Dashboard**). Sidebar hanya menampilkan **Dashboard**, **KRS Blok**, **Transkrip & IPK**, dan **Rotasi Koas**. | [x] |
| MT-03 | Saat login sebagai `mahasiswa`, akses URL `/mahasiswa`, `/blok`, atau `/penilaian` langsung di address bar. | Akses ditolak / dialihkan oleh `ProtectedRoute`; data admin tidak terbuka. | [x] |
| MT-04 | Klik **Keluar / Logout** di sidebar, lalu akses `/krs` langsung. | Sesi berakhir dan browser otomatis diarahkan ke `/login`. | [x] |

### Skenario 2 — Master Data & Kurikulum Blok (Level 1)
*Login sebagai **`admin@fk.dinus.ac.id`**.*

| ID | Langkah Pengujian | Hasil yang Diharapkan | Status |
| :--- | :--- | :--- | :---: |
| MT-05 | Buka menu **Master Mahasiswa** (`/mahasiswa`), uji kolom pencarian `Nadia` dan filter status `cuti`. | Daftar terfilter tepat (`A12.2024.00001` untuk `Nadia`; `A12.2024.00003` Siti Aminah untuk `cuti`) dengan kontrol pagination rapi. | [x] |
| MT-06 | Tambah mahasiswa baru dengan format NIM tidak valid (mis. `12345`), lalu perbaiki menjadi `A12.2025.00099`. | Input tidak valid ditolak dengan pesan validasi; format `A12.2025.00099` tersimpan dan muncul di tabel. | [x] |
| MT-07 | Buka menu **Kurikulum & Blok** (`/blok`), coba buat blok baru dengan total bobot komponen `90%` atau nilai minimal `OSCE < 70`. | Sistem menolak penyimpanan sebelum masuk DB dengan pesan error validasi bobot `100%` / ambang `OSCE >= 70`. | [x] |
| MT-08 | Edit blok `BLK-1.1` lalu tambahkan `BLK-2.1` sebagai prasyaratnya (padahal `BLK-2.1` mensyaratkan `BLK-1.1`). | Sistem menolak penyimpanan karena mendeteksi siklus prasyarat (*circular dependency*). | [x] |

### Skenario 3 — Registrasi KRS Blok & Aturan Bisnis (Level 2)
| ID | Langkah Pengujian | Hasil yang Diharapkan | Status |
| :--- | :--- | :--- | :---: |
| MT-09 | Login sebagai `mahasiswa1@mhs.dinus.ac.id`, buka menu **KRS Blok** (`/krs`), coba daftarkan `BLK-2.1` (*Patologi & Imunologi Dasar*). | Registrasi ditolak dengan keterangan bahwa prasyarat `BLK-1.1` belum lulus. | [x] |
| MT-10 | Pada halaman yang sama, daftarkan `BLK-1.1` (*Anatomi & Fisiologi Dasar*, `6` SKS). | Registrasi berhasil (`201`), `BLK-1.1` muncul di daftar KRS semester `1` dengan status `Belum Dinilai` dan total SKS menjadi `6 / 24`. | [x] |
| MT-11 | Coba daftarkan ulang `BLK-1.1` yang berstatus `Belum Dinilai`. | Sistem menolak pengambilan ganda blok yang masih aktif/belum dinilai. | [x] |
| MT-12 | Login sebagai `admin@fk.dinus.ac.id`, buka **KRS Blok** (`/krs`), pilih mahasiswa `A12.2024.00003` (**Siti Aminah**, status `cuti`), lalu coba daftarkan blok apa pun. | Registrasi ditolak karena status mahasiswa tidak `aktif`. | [x] |

### Skenario 4 — Penilaian Multi-Komponen, Remedial, Lock, & Audit Log (Level 3)
*Prasyarat: `BLK-1.1` sudah terdaftar di KRS milik `Nadia Kusuma Putri` pada Skenario 3.*

| ID | Langkah Pengujian | Hasil yang Diharapkan | Status |
| :--- | :--- | :--- | :---: |
| MT-13 | Login sebagai `dosen.fk@fk.dinus.ac.id`, buka **Penilaian Blok** (`/penilaian`). | Dropdown blok hanya menampilkan blok yang diampu (`BLK-1.1` dan `BLK-2.1` pada TA aktif `2026/2027-1`), tidak menampilkan `BLK-1.2`. | [x] |
| MT-14 | Pilih `BLK-1.1`, input nilai awal untuk `Nadia`: `MCQ=85`, `PBL=85`, `Skills_Lab=85`, dan `OSCE=65`, lalu simpan. | Nilai akhir tinggi (~`80.00`), namun status kelulusan tetap **`Tidak Lulus`** karena komponen wajib `OSCE < 70`. | [x] |
| MT-15 | Klik tombol **Remedial** pada kolom `OSCE` milik `Nadia`, masukkan nilai `88`, lalu simpan. | Nilai efektif `OSCE` terpotong otomatis menjadi maksimal **`70.00`**, nilai akhir terhitung ulang, dan status berubah menjadi **`Lulus`**. | [x] |
| MT-16 | Klik ikon/tombol **Audit Log** pada baris `Nadia`. | Riwayat perubahan nilai awal dan remedial tercatat kronologis beserta nilai lama, nilai baru, jenis perubahan, dan aktor. | [x] |
| MT-17 | Login sebagai `admin@fk.dinus.ac.id`, buka **Penilaian Blok** -> `BLK-1.1`, lalu klik **Kunci Nilai** pada baris `Nadia`. | Status baris terkunci (`Locked`). Saat login kembali sebagai `dosen.fk@fk.dinus.ac.id`, input/ubah nilai pada baris tersebut ditolak. | [x] |
| MT-18 | Sebagai `admin@fk.dinus.ac.id`, klik ikon **Admin Override** pada sel nilai baris terkunci tersebut: coba simpan tanpa alasan, lalu simpan dengan alasan `"Koreksi berkas OSCE"`. | Tanpa alasan ditolak (`400`); dengan alasan berhasil tersimpan dan muncul entri `ADMIN_OVERRIDE` baru di **Audit Log**. | [x] |

### Skenario 5 — Transkrip Akademik & Ekspor CSV/PDF (Level 3)
| ID | Langkah Pengujian | Hasil yang Diharapkan | Status |
| :--- | :--- | :--- | :---: |
| MT-19 | Login sebagai `mahasiswa1@mhs.dinus.ac.id`, buka menu **Transkrip & IPK** (`/transkrip`). | Ringkasan IPS semester `1`, IPK kumulatif, total SKS lulus (`6`), dan rincian nilai `BLK-1.1` tampil akurat tanpa error. | [x] |
| MT-20 | Klik tombol **Ekspor CSV** dan **Ekspor PDF** pada halaman transkrip. | Kedua file terunduh dengan sukses, tidak kosong (`0 bytes`), dan isi tabel/angka di file CSV serta PDF terbaca rapi sesuai data di layar. | [x] |

### Skenario 6 — Penjadwalan Rotasi Koas (Level 4 Jalur A)
| ID | Langkah Pengujian | Hasil yang Diharapkan | Status |
| :--- | :--- | :--- | :---: |
| MT-21 | Login sebagai `admin@fk.dinus.ac.id`, buka menu **Rotasi Koas** (`/koas`). Jalankan generator jadwal untuk **Angkatan `2022`** dengan seluruh periode gelombang (`1`–`4`). | Generator sukses menjadwalkan seluruh mahasiswa aktif angkatan `2022` (`Arif Rahman Hakim` & `Dewi Lestari`) ke `4` departemen wajib tanpa bentrok periode per mahasiswa. | [x] |
| MT-22 | Uji kasus *infeasible*: pada generator, centang hanya `2` periode (kurang dari `4` departemen wajib), lalu klik Generate. | Muncul pesan error penjadwalan tidak *feasible* (`422`), dan jadwal valid yang sudah tersimpan sebelumnya tetap utuh (rollback transaksi penuh). | [x] |
| MT-23 | Login sebagai `koas1@mhs.dinus.ac.id`, buka menu **Rotasi Koas** (`/koas`). | Jadwal rotasi stase milik `Arif Rahman Hakim` per periode gelombang dan rumah sakit mitra tampil rapi, sedangkan form kontrol generate admin tidak muncul. | [x] |

---

## 3. Catatan Hasil Eksekusi

| Tanggal Uji | Penguji | Versi / Commit | Ringkasan Hasil (`Pass` / `Fail` & Catatan) |
| :--- | :--- | :--- | :--- |
| *(06/12/2026)* | *(noven)* | *(branch / hash)* | *23/23 skenario PASS tanpa error* |
