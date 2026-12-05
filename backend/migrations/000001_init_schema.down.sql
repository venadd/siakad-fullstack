-- Down Migration 000001: Drop all tables and enums for siakad_kedokteran

DROP TABLE IF EXISTS jadwal_rotasi_koas;
DROP TABLE IF EXISTS kapasitas_rotasi;
DROP TABLE IF EXISTS periode_rotasi;
DROP TABLE IF EXISTS departemen_klinik;
DROP TABLE IF EXISTS rumah_sakit;
DROP TABLE IF EXISTS konversi_nilai;
DROP TABLE IF EXISTS audit_log_nilai;
DROP TABLE IF EXISTS nilai_komponen;
DROP TABLE IF EXISTS krs_blok;
DROP TABLE IF EXISTS blok_dosen;
DROP TABLE IF EXISTS blok_komponen;
DROP TABLE IF EXISTS blok_prasyarat;
DROP TABLE IF EXISTS blok;
DROP TABLE IF EXISTS tahun_akademik;
DROP TABLE IF EXISTS dosen;
DROP TABLE IF EXISTS mahasiswa;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS jenis_perubahan_nilai;
DROP TYPE IF EXISTS status_kelulusan;
DROP TYPE IF EXISTS jenis_komponen;
DROP TYPE IF EXISTS status_mahasiswa;
DROP TYPE IF EXISTS user_role;
