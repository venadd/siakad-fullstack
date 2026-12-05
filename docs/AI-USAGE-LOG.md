# AI Usage Log (`siakad_kedokteran`)

Dokumen ini mencatat penggunaan asisten AI dalam perancangan, implementasi, dan verifikasi proyek SIAKAD Program Studi Kedokteran.

---

## Entri #1 — Perancangan Arsitektur Modular Agent Skills & Instruksi Proyek

- **Tanggal:** 2026-12-05
- **Fase:** Inisialisasi Arsitektur & Standar Pengembangan
- **Konteks / Prompt:**
  Membuat sistem modular Agent Skills di `.agent/skills/` berdasarkan `SPEC.md` dan skema DBML `siakad_kedokteran`, memperbarui `AGENTS.md` sebagai rujukan otomatis lintas sesi, serta menyiapkan `docs/AI-USAGE-LOG.md`.
- **Artefak yang Dihasilkan:**
  1. `.agent/skills/medical-domain-rules/SKILL.md` — Aturan bisnis KRS Blok, komponen & remedial (cap 70), kelulusan wajib OSCE >= 70, `audit_log_nilai` transaksional, IPS/IPK, dan rotasi koas (Level 4A).
  2. `.agent/skills/go-clean-backend/SKILL.md` — Standar layer `handler -> service -> repository`, `context.Context`, error wrapping, transaksi `defer tx.Rollback()`, dan optimistic locking (`version`).
  3. `.agent/skills/postgres-schema-guard/SKILL.md` — Keselarasan skema DBML, `CHECK` constraints (format NIM, rentang `0..100`, `blok_id <> prasyarat_blok_id`), parameterized query `$1..$n`, dan SHA-256 hash pada `refresh_tokens`.
  4. `.agent/skills/react-ts-pragmatic-ui/SKILL.md` — TypeScript strict tanpa `any`, TanStack Query, explicit `loading`/`error`/`empty` states, validasi cell nilai `0–100`, dan UI akademik kontras tinggi.
  5. `.agent/skills/qa-security-verifier/SKILL.md` — Penegakan RBAC & kepemilikan data backend serta daftar wajib table-driven unit test di Go.
  6. `AGENTS.md` — Panduan root repository yang mengikat seluruh sesi ke 5 skill di atas dan `SPEC.md`.
- **Verifikasi & Refleksi:**
  - Seluruh aturan pada 5 skill telah diverifikasi konsistensinya terhadap `SPEC.md` dan DBML `siakad_kedokteran` (termasuk pola regex NIM `^[A-Z][0-9]{2}\.[0-9]{4}\.[0-9]{5}$`, batas SKS 24, batas remedial 70, dan aturan OSCE >= 70).
  - Pemisahan skill berdasarkan domain dan layer menjaga konteks AI tetap fokus dan mencegah pelanggaran aturan bisnis maupun kebocoran SQL/logika antar layer saat implementasi kode dimulai.

---

## Entri #2 — Fase 1: Requirement Analysis (`SPEC.md`, `DESIGN.md`, & DBML)

- **Tanggal:** 2026-12-05
- **Fase:** Requirement Analysis (Pra-Implementasi)
- **Konteks / Prompt:**
  Melakukan analisis kebutuhan teknis menyeluruh atas `SPEC.md`, `DESIGN.md`, dan skema DBML `siakad_kedokteran` tanpa menulis kode implementasi, serta mendokumentasikan hasilnya di `docs/REQUIREMENT-ANALYSIS.md`.
- **Artefak yang Dihasilkan:**
  - `docs/REQUIREMENT-ANALYSIS.md` — Berisi pemetaan 18 tabel & 5 enum (Level 1 s.d. Level 4A), matriks aturan bisnis kritis (penegakan DB vs Service), serta 6 poin ambiguitas & asumsi resmi untuk dicantumkan di `README.md`.
- **Verifikasi & Refleksi:**
  - Seluruh 18 tabel DBML terverifikasi selaras dengan kebutuhan Level 1–3 dan Level 4A.
  - Ditemukan dua catatan sinkronisasi minor (regex NIM `^A12\.\d{4}\.\d{5}$` pada `SPEC.md` vs pola umum pada skill, serta belum adanya seksi halaman khusus Level 4A di `DESIGN.md`) yang sudah didokumentasikan agar konsisten saat implementasi.

