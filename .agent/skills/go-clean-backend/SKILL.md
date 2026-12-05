---
name: go-clean-backend
description: Standar arsitektur Go Clean Backend (handler -> service -> repository), penanganan context dan error wrapping, transaksi PostgreSQL, serta optimistic locking. Gunakan saat membuat atau memodifikasi kode Go di direktori /backend.
---

# Go Clean Backend Rules (`/backend`)

## 1. Pemisahan Layer yang Ketat
- **`handler/`**: Parse request HTTP, validasi payload dasar, panggil `service`, dan tulis response JSON + HTTP status code.
- **`service/`**: Seluruh aturan bisnis, validasi lintas baris/tabel, dan orkestrasi transaksi database.
- **`repository/`**: Eksekusi query SQL PostgreSQL dan mapping row ke struct `domain`.
- **Larangan Keras:** Dilarang menulis query SQL di `handler` atau `service`. Dilarang menaruh logika bisnis di `handler` atau `repository`.

## 2. Context & Error Handling
- Teruskan `ctx context.Context` sebagai parameter pertama di seluruh method `service` dan `repository`.
- **Dilarang menelan error** (`_ = err` atau `if err != nil { return nil }` tanpa penanganan).
- Gunakan error wrapping eksplisit: `fmt.Errorf("namaOperasi: %w", err)`.
- Petakan domain error secara akurat ke HTTP status code:
  - `400 Bad Request`: validasi input atau pelanggaran aturan bisnis (misal SKS > 24, prasyarat belum lulus).
  - `401 Unauthorized`: token hilang, tidak valid, atau kedaluwarsa.
  - `403 Forbidden`: role tidak berhak atau nilai sudah dikunci (`is_locked = true`).
  - `404 Not Found`: resource tidak ditemukan.
  - `409 Conflict`: duplikasi unique key (NIM/email/kode) atau bentrok optimistic locking.
  - `422 Unprocessable Entity`: penjadwalan rotasi koas infeasible.

## 3. Transaksi & Optimistic Locking
- Operasi multi-tabel (registrasi KRS, simpan blok + komponen, input nilai + kalkulasi `krs_blok` + `audit_log_nilai`, generate jadwal koas) wajib dijalankan dalam satu transaksi database dengan `defer tx.Rollback()`.
- Terapkan **optimistic locking** pada pembaruan `krs_blok` dan `nilai_komponen` menggunakan kolom `version`:
  ```sql
  UPDATE nilai_komponen
  SET ..., version = version + 1, updated_at = now()
  WHERE id = $1 AND version = $2
  ```
- Jika `RowsAffected() == 0` saat record ada, kembalikan `409 Conflict` agar tidak terjadi lost update.
