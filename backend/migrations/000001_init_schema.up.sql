-- Migration 000001: Initial Schema for siakad_kedokteran (Level 1-3 & Level 4A)

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- =====================================================
-- 1. ENUMS
-- =====================================================

CREATE TYPE user_role AS ENUM (
    'admin_akademik',
    'dosen',
    'mahasiswa'
);

CREATE TYPE status_mahasiswa AS ENUM (
    'aktif',
    'cuti',
    'lulus',
    'dropout'
);

CREATE TYPE jenis_komponen AS ENUM (
    'MCQ',
    'PBL',
    'Skills_Lab',
    'OSCE'
);

CREATE TYPE status_kelulusan AS ENUM (
    'BELUM_DINILAI',
    'LULUS',
    'TIDAK_LULUS'
);

CREATE TYPE jenis_perubahan_nilai AS ENUM (
    'INPUT_NILAI',
    'UPDATE_NILAI',
    'INPUT_REMEDIAL',
    'ADMIN_OVERRIDE'
);

-- =====================================================
-- 2. AUTHENTICATION & USER MANAGEMENT
-- =====================================================

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email varchar(150) NOT NULL UNIQUE,
    password_hash text NOT NULL,
    role user_role NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE refresh_tokens (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    revoked boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);

-- =====================================================
-- 3. MASTER DATA
-- =====================================================

CREATE TABLE mahasiswa (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid UNIQUE REFERENCES users(id) ON DELETE SET NULL,
    nim varchar(20) NOT NULL UNIQUE,
    nama varchar(150) NOT NULL,
    email varchar(150) NOT NULL UNIQUE,
    angkatan int NOT NULL,
    status status_mahasiswa NOT NULL DEFAULT 'aktif',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT chk_mahasiswa_nim_format CHECK (nim ~ '^A12\.[0-9]{4}\.[0-9]{5}$'),
    CONSTRAINT chk_mahasiswa_angkatan CHECK (angkatan >= 1990 AND angkatan <= 2100)
);

CREATE INDEX idx_mahasiswa_nama ON mahasiswa(nama);
CREATE INDEX idx_mahasiswa_angkatan_status ON mahasiswa(angkatan, status);

CREATE TABLE dosen (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid UNIQUE REFERENCES users(id) ON DELETE SET NULL,
    nip varchar(30) NOT NULL UNIQUE,
    nama varchar(150) NOT NULL,
    email varchar(150) NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_dosen_nama ON dosen(nama);

-- =====================================================
-- 4. MASTER TAHUN AKADEMIK
-- =====================================================

CREATE TABLE tahun_akademik (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kode varchar(15) NOT NULL UNIQUE,
    tahun_mulai int NOT NULL,
    tahun_selesai int NOT NULL,
    semester int NOT NULL,
    tanggal_mulai date NOT NULL,
    tanggal_selesai date NOT NULL,
    is_aktif boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT chk_tahun_akademik_semester CHECK (semester IN (1, 2)),
    CONSTRAINT chk_tahun_akademik_tahun CHECK (tahun_selesai >= tahun_mulai),
    CONSTRAINT chk_tahun_akademik_tanggal CHECK (tanggal_selesai >= tanggal_mulai)
);

CREATE INDEX idx_tahun_akademik_mulai_sem ON tahun_akademik(tahun_mulai, semester);
CREATE INDEX idx_tahun_akademik_is_aktif ON tahun_akademik(is_aktif);

-- =====================================================
-- 5. KURIKULUM BERBASIS BLOK
-- =====================================================

CREATE TABLE blok (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kode varchar(20) NOT NULL UNIQUE,
    nama varchar(150) NOT NULL,
    sks int NOT NULL,
    semester int NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT chk_blok_sks CHECK (sks > 0),
    CONSTRAINT chk_blok_semester CHECK (semester >= 1 AND semester <= 8)
);

CREATE INDEX idx_blok_semester ON blok(semester);

CREATE TABLE blok_prasyarat (
    blok_id uuid NOT NULL REFERENCES blok(id) ON DELETE CASCADE,
    prasyarat_blok_id uuid NOT NULL REFERENCES blok(id) ON DELETE CASCADE,
    PRIMARY KEY (blok_id, prasyarat_blok_id),
    CONSTRAINT chk_blok_prasyarat_no_self CHECK (blok_id <> prasyarat_blok_id)
);

CREATE INDEX idx_blok_prasyarat_prasyarat_id ON blok_prasyarat(prasyarat_blok_id);

CREATE TABLE blok_komponen (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    blok_id uuid NOT NULL REFERENCES blok(id) ON DELETE CASCADE,
    nama_komponen jenis_komponen NOT NULL,
    bobot numeric(5,2) NOT NULL,
    nilai_minimal_lulus numeric(5,2) NOT NULL DEFAULT 60.00,
    is_wajib boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_blok_komponen_blok_nama UNIQUE (blok_id, nama_komponen),
    CONSTRAINT chk_blok_komponen_bobot CHECK (bobot >= 0 AND bobot <= 100),
    CONSTRAINT chk_blok_komponen_min_lulus CHECK (nilai_minimal_lulus >= 0 AND nilai_minimal_lulus <= 100),
    CONSTRAINT chk_blok_komponen_osce_min CHECK (nama_komponen <> 'OSCE' OR nilai_minimal_lulus >= 70.00)
);

CREATE INDEX idx_blok_komponen_blok_id ON blok_komponen(blok_id);

-- =====================================================
-- 6. PENUGASAN DOSEN
-- =====================================================

CREATE TABLE blok_dosen (
    blok_id uuid NOT NULL REFERENCES blok(id) ON DELETE CASCADE,
    dosen_id uuid NOT NULL REFERENCES dosen(id) ON DELETE CASCADE,
    tahun_akademik_id uuid NOT NULL REFERENCES tahun_akademik(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (blok_id, dosen_id, tahun_akademik_id)
);

CREATE INDEX idx_blok_dosen_dosen_ta ON blok_dosen(dosen_id, tahun_akademik_id);

-- =====================================================
-- 7. KRS BLOK / REGISTRASI BLOK
-- =====================================================

CREATE TABLE krs_blok (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    mahasiswa_id uuid NOT NULL REFERENCES mahasiswa(id) ON DELETE CASCADE,
    blok_id uuid NOT NULL REFERENCES blok(id) ON DELETE RESTRICT,
    tahun_akademik_id uuid NOT NULL REFERENCES tahun_akademik(id) ON DELETE RESTRICT,
    semester_ambil int NOT NULL,
    attempt_ke int NOT NULL DEFAULT 1,
    nilai_akhir numeric(5,2),
    nilai_huruf varchar(2),
    status status_kelulusan NOT NULL DEFAULT 'BELUM_DINILAI',
    is_locked boolean NOT NULL DEFAULT false,
    version int NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_krs_blok_attempt UNIQUE (mahasiswa_id, blok_id, attempt_ke),
    CONSTRAINT chk_krs_blok_semester_ambil CHECK (semester_ambil >= 1),
    CONSTRAINT chk_krs_blok_attempt CHECK (attempt_ke >= 1),
    CONSTRAINT chk_krs_blok_nilai_akhir CHECK (nilai_akhir IS NULL OR (nilai_akhir >= 0 AND nilai_akhir <= 100)),
    CONSTRAINT chk_krs_blok_version CHECK (version >= 1)
);

CREATE INDEX idx_krs_blok_mhs_sem_ta ON krs_blok(mahasiswa_id, semester_ambil, tahun_akademik_id);
CREATE INDEX idx_krs_blok_blok_ta ON krs_blok(blok_id, tahun_akademik_id);
CREATE INDEX idx_krs_blok_mhs_status ON krs_blok(mahasiswa_id, status);

-- =====================================================
-- 8. NILAI KOMPONEN & REMEDIAL
-- =====================================================

CREATE TABLE nilai_komponen (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    krs_blok_id uuid NOT NULL REFERENCES krs_blok(id) ON DELETE CASCADE,
    blok_komponen_id uuid NOT NULL REFERENCES blok_komponen(id) ON DELETE RESTRICT,
    nilai_awal numeric(5,2),
    nilai_remedial numeric(5,2),
    nilai_efektif numeric(5,2),
    version int NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_nilai_komponen_krs_komp UNIQUE (krs_blok_id, blok_komponen_id),
    CONSTRAINT chk_nilai_komponen_awal CHECK (nilai_awal IS NULL OR (nilai_awal >= 0 AND nilai_awal <= 100)),
    CONSTRAINT chk_nilai_komponen_remedial CHECK (nilai_remedial IS NULL OR (nilai_remedial >= 0 AND nilai_remedial <= 100)),
    CONSTRAINT chk_nilai_komponen_efektif CHECK (nilai_efektif IS NULL OR (nilai_efektif >= 0 AND nilai_efektif <= 100)),
    CONSTRAINT chk_nilai_komponen_version CHECK (version >= 1)
);

CREATE INDEX idx_nilai_komponen_blok_komponen_id ON nilai_komponen(blok_komponen_id);

-- =====================================================
-- 9. AUDIT LOG PERUBAHAN NILAI
-- =====================================================

CREATE TABLE audit_log_nilai (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    nilai_komponen_id uuid NOT NULL REFERENCES nilai_komponen(id) ON DELETE RESTRICT,
    diubah_oleh uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    jenis_perubahan jenis_perubahan_nilai NOT NULL,
    nilai_lama numeric(5,2),
    nilai_baru numeric(5,2) NOT NULL,
    alasan text,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT chk_audit_nilai_lama CHECK (nilai_lama IS NULL OR (nilai_lama >= 0 AND nilai_lama <= 100)),
    CONSTRAINT chk_audit_nilai_baru CHECK (nilai_baru >= 0 AND nilai_baru <= 100)
);

CREATE INDEX idx_audit_log_nilai_komponen_id ON audit_log_nilai(nilai_komponen_id);
CREATE INDEX idx_audit_log_nilai_diubah_oleh ON audit_log_nilai(diubah_oleh);
CREATE INDEX idx_audit_log_nilai_created_at ON audit_log_nilai(created_at);

-- =====================================================
-- 10. KONVERSI NILAI AKADEMIK
-- =====================================================

CREATE TABLE konversi_nilai (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    nilai_huruf varchar(2) NOT NULL UNIQUE,
    nilai_minimum numeric(5,2) NOT NULL UNIQUE,
    bobot_ipk numeric(3,2) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT chk_konversi_nilai_min CHECK (nilai_minimum >= 0 AND nilai_minimum <= 100),
    CONSTRAINT chk_konversi_bobot_ipk CHECK (bobot_ipk >= 0 AND bobot_ipk <= 4.00)
);

-- =====================================================
-- 11. LEVEL 4A - MASTER ROTASI KOAS
-- =====================================================

CREATE TABLE rumah_sakit (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kode varchar(20) NOT NULL UNIQUE,
    nama varchar(150) NOT NULL,
    kota varchar(100) NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE departemen_klinik (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kode varchar(20) NOT NULL UNIQUE,
    nama varchar(100) NOT NULL,
    durasi_minggu int NOT NULL,
    wajib boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT chk_departemen_durasi CHECK (durasi_minggu > 0)
);

CREATE TABLE periode_rotasi (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    nama_periode varchar(50) NOT NULL,
    tanggal_mulai date NOT NULL,
    tanggal_selesai date NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT chk_periode_rotasi_tanggal CHECK (tanggal_selesai >= tanggal_mulai)
);

-- =====================================================
-- 12. KAPASITAS ROTASI PER RUMAH SAKIT
-- =====================================================

CREATE TABLE kapasitas_rotasi (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    departemen_id uuid NOT NULL REFERENCES departemen_klinik(id) ON DELETE CASCADE,
    rumah_sakit_id uuid NOT NULL REFERENCES rumah_sakit(id) ON DELETE CASCADE,
    periode_id uuid NOT NULL REFERENCES periode_rotasi(id) ON DELETE CASCADE,
    kuota int NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_kapasitas_rotasi UNIQUE (departemen_id, rumah_sakit_id, periode_id),
    CONSTRAINT chk_kapasitas_kuota CHECK (kuota >= 0)
);

CREATE INDEX idx_kapasitas_rotasi_periode_id ON kapasitas_rotasi(periode_id);

-- =====================================================
-- 13. JADWAL ROTASI KOAS
-- =====================================================

CREATE TABLE jadwal_rotasi_koas (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    mahasiswa_id uuid NOT NULL REFERENCES mahasiswa(id) ON DELETE CASCADE,
    departemen_id uuid NOT NULL REFERENCES departemen_klinik(id) ON DELETE RESTRICT,
    rumah_sakit_id uuid NOT NULL REFERENCES rumah_sakit(id) ON DELETE RESTRICT,
    periode_id uuid NOT NULL REFERENCES periode_rotasi(id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT uq_jadwal_koas_mhs_dept UNIQUE (mahasiswa_id, departemen_id),
    CONSTRAINT uq_jadwal_koas_mhs_periode UNIQUE (mahasiswa_id, periode_id)
);

CREATE INDEX idx_jadwal_koas_slot ON jadwal_rotasi_koas(departemen_id, rumah_sakit_id, periode_id);
