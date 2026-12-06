# Instruksi Proyek: SIAKAD Program Studi Kedokteran (`siakad_kedokteran`)

Seluruh sesi pengerjaan di repository ini wajib merujuk pada [SPEC.md](./SPEC.md) sebagai *Single Source of Truth* (SSOT) fungsional/teknis, [DESIGN.md](./DESIGN.md) sebagai pedoman resmi desain UI/UX, serta mematuhi aturan permanen workspace dan skill modular pada `.agent/skills/`.

---

## Aturan Permanen Workspace

### 1. Stack Wajib
- **Backend:** Go dengan arsitektur berlapis ketat: `internal/handler` $\rightarrow$ `internal/service` $\rightarrow$ `internal/repository` $\rightarrow$ `internal/domain`.
- **Database:** PostgreSQL dengan *versioned SQL migrations* (`up` dan `down`) di `backend/migrations/`.
- **Frontend:** React + TypeScript (Vite + TanStack Query).

### 2. Aturan Go & Database
- Teruskan `context.Context` secara konsisten dari `handler` hingga layer `repository`.
- Gunakan **database transaction** (`defer tx.Rollback()`) untuk seluruh operasi multi-tabel.
- **Dilarang menelan error** (`_ = err`); gunakan *error wrapping* eksplisit (`fmt.Errorf("...: %w", err)`).
- Wajib menggunakan **parameterized query** (`$1, $2, ...`) untuk seluruh query SQL guna mencegah SQL injection.

### 3. Aturan Keamanan & Otorisasi
- **Dilarang hardcode secret/credentials** di dalam kode atau repository; gunakan environment variables dengan template `.env.example`.
- Seluruh validasi input dan otorisasi berbasis role (`admin_akademik`, `dosen`, `mahasiswa`) serta kepemilikan data **wajib ditegakkan di backend** (middleware & service layer).

### 4. Aturan Frontend & Desain UI/UX
- Setiap halaman atau komponen pengambil data wajib menangani dan merender **`loading state`**, **`error state`**, dan **`empty state`** secara eksplisit.
- Seluruh antarmuka di `/frontend` wajib mematuhi [DESIGN.md](./DESIGN.md) (identitas visual UDINUS, sistem warna, tipografi, hierarki informasi, konsistensi komponen, dan pengalaman berbasis role).

### 5. Disiplin Dokumentasi AI
- Setiap kali selesai mengerjakan sebuah modul atau memperbaiki bug, wajib mencatat **ringkasan prompt, output, hasil verifikasi, dan koreksi manual** ke dalam [docs/AI-USAGE-LOG.md](./docs/AI-USAGE-LOG.md).

### 6. Disiplin Git Workflow
- **Dilarang otomatis melakukan `git commit`, `git merge`, atau `git push` ke GitHub untuk setiap phase atau perubahan.** Operasi commit, merge, maupun push hanya boleh dijalankan setelah mendapat izin atau perintah eksplisit dari pengguna.
- **Dilarang mengerjakan fitur langsung di branch `main`.** Saat diminta mulai fitur/level baru, buat branch baru per fitur atau level terlebih dahulu (contoh: `feat/db-migrations`, `feat/level-1-master-data`, `feat/level-2-auth-krs`, `feat/level-3-penilaian-transkrip`, `feat/level-4a-rotasi-koas`).
- Saat diminta melakukan commit oleh pengguna, buat commit kecil yang bermakna per unit perubahan dengan pesan deskriptif (format *Conventional Commits*, mis. `feat(krs): ...`, `fix(nilai): ...`, `test(koas): ...`), bukan satu commit besar di akhir.
- Merge ke `main` (dengan `--no-ff` agar riwayat branch terlihat) dan `git push` hanya dilakukan ketika fitur selesai, teruji, dan disetujui/diminta oleh pengguna.

---

## Agent Skills Modular (`.agent/skills/`)

Selalu baca `SKILL.md` yang relevan sebelum memodifikasi kode pada domain atau layer terkait:

1. **[medical-domain-rules](.agent/skills/medical-domain-rules/SKILL.md)** — Logika KRS Blok, penilaian komponen, remedial, kelulusan OSCE, audit log nilai, transkrip/IPK, dan penjadwalan rotasi koas (Level 4A).
2. **[go-clean-backend](.agent/skills/go-clean-backend/SKILL.md)** — Standar layer Go (`handler -> service -> repository`), `context.Context`, error wrapping, transaksi DB, dan optimistic locking.
3. **[postgres-schema-guard](.agent/skills/postgres-schema-guard/SKILL.md)** — Keselarasan DBML, `CHECK` constraints, parameterized query `$1..$n`, dan SHA-256 hash untuk `refresh_tokens`.
4. **[react-ts-pragmatic-ui](.agent/skills/react-ts-pragmatic-ui/SKILL.md)** — TypeScript strict tanpa `any`, TanStack Query, explicit `loading`/`error`/`empty` state, dan validasi nilai `0–100`.
5. **[qa-security-verifier](.agent/skills/qa-security-verifier/SKILL.md)** — Penegakan RBAC/kepemilikan data backend dan table-driven unit tests Go untuk seluruh edge case.
