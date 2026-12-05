-- Migration 000002: Align mahasiswa.nim CHECK constraint with ^[A-Z][0-9]{2}\.[0-9]{4}\.[0-9]{5}$

ALTER TABLE mahasiswa DROP CONSTRAINT IF EXISTS chk_mahasiswa_nim_format;
ALTER TABLE mahasiswa
    ADD CONSTRAINT chk_mahasiswa_nim_format
    CHECK (nim ~ '^[A-Z][0-9]{2}\.[0-9]{4}\.[0-9]{5}$');
