-- Down Migration 000002: Restore A12-only mahasiswa.nim CHECK constraint

ALTER TABLE mahasiswa DROP CONSTRAINT IF EXISTS chk_mahasiswa_nim_format;
ALTER TABLE mahasiswa
    ADD CONSTRAINT chk_mahasiswa_nim_format
    CHECK (nim ~ '^A12\.[0-9]{4}\.[0-9]{5}$');
