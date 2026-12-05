-- Seed Data Awal: SIAKAD Program Studi Kedokteran (siakad_kedokteran)
-- Password default seluruh akun demo: "Password123!"
-- Catatan: Hash bcrypt ($2a$10$) di-generate untuk "Password123!"

-- 1. Konversi Nilai Akademik
INSERT INTO konversi_nilai (nilai_huruf, nilai_minimum, bobot_ipk) VALUES
    ('A',  80.00, 4.00),
    ('B+', 75.00, 3.50),
    ('B',  70.00, 3.00),
    ('C+', 65.00, 2.50),
    ('C',  60.00, 2.00),
    ('D',  50.00, 1.00),
    ('E',   0.00, 0.00)
ON CONFLICT (nilai_huruf) DO NOTHING;

-- 2. Akun Demo Users (Admin Akademik, Dosen, Mahasiswa)
INSERT INTO users (id, email, password_hash, role) VALUES
    ('11111111-1111-1111-1111-111111111101', 'admin@fk.dinus.ac.id', '$2a$10$jxF070VEgP03f1VnHcUhieZ7Oa6xvjNiqf6xTSKXc3gTRAdkr1zhW', 'admin_akademik'),
    ('11111111-1111-1111-1111-111111111102', 'dosen.fk@fk.dinus.ac.id', '$2a$10$jxF070VEgP03f1VnHcUhieZ7Oa6xvjNiqf6xTSKXc3gTRAdkr1zhW', 'dosen'),
    ('11111111-1111-1111-1111-111111111103', 'mahasiswa1@mhs.dinus.ac.id', '$2a$10$jxF070VEgP03f1VnHcUhieZ7Oa6xvjNiqf6xTSKXc3gTRAdkr1zhW', 'mahasiswa'),
    ('11111111-1111-1111-1111-111111111104', 'koas1@mhs.dinus.ac.id', '$2a$10$jxF070VEgP03f1VnHcUhieZ7Oa6xvjNiqf6xTSKXc3gTRAdkr1zhW', 'mahasiswa')
ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash;

-- 3. Master Dosen
INSERT INTO dosen (id, user_id, nip, nama, email) VALUES
    ('22222222-2222-2222-2222-222222222201', '11111111-1111-1111-1111-111111111102', '198005152005011001', 'dr. Hendra Wijaya, Sp.PD', 'dosen.fk@fk.dinus.ac.id'),
    ('22222222-2222-2222-2222-222222222202', NULL, '198508202010122002', 'dr. Ratna Sari, M.Med.Ed', 'ratna.sari@fk.dinus.ac.id')
ON CONFLICT (nip) DO NOTHING;

-- 4. Master Mahasiswa (Sarjana & Koas)
INSERT INTO mahasiswa (id, user_id, nim, nama, email, angkatan, status) VALUES
    ('33333333-3333-3333-3333-333333333301', '11111111-1111-1111-1111-111111111103', 'A12.2024.00001', 'Nadia Kusuma Putri', 'mahasiswa1@mhs.dinus.ac.id', 2024, 'aktif'),
    ('33333333-3333-3333-3333-333333333302', NULL, 'A12.2024.00002', 'Bima Pratama', 'bima.pratama@mhs.dinus.ac.id', 2024, 'aktif'),
    ('33333333-3333-3333-3333-333333333303', NULL, 'A12.2024.00003', 'Siti Aminah', 'siti.aminah@mhs.ac.id', 2024, 'cuti'),
    ('33333333-3333-3333-3333-333333333304', '11111111-1111-1111-1111-111111111104', 'A12.2022.00001', 'Arif Rahman Hakim', 'koas1@mhs.dinus.ac.id', 2022, 'aktif'),
    ('33333333-3333-3333-3333-333333333305', NULL, 'A12.2022.00002', 'Dewi Lestari', 'dewi.lestari@mhs.dinus.ac.id', 2022, 'aktif')
ON CONFLICT (nim) DO NOTHING;

-- 5. Master Tahun Akademik
INSERT INTO tahun_akademik (id, kode, tahun_mulai, tahun_selesai, semester, tanggal_mulai, tanggal_selesai, is_aktif) VALUES
    ('44444444-4444-4444-4444-444444444401', '2025/2026-2', 2025, 2026, 2, '2026-02-01', '2026-07-15', false),
    ('44444444-4444-4444-4444-444444444402', '2026/2027-1', 2026, 2027, 1, '2026-09-01', '2027-01-31', true)
ON CONFLICT (kode) DO NOTHING;

-- 6. Master Blok Kurikulum Berjenjang
INSERT INTO blok (id, kode, nama, sks, semester) VALUES
    ('55555555-5555-5555-5555-555555555501', 'BLK-1.1', 'Anatomi & Fisiologi Dasar', 6, 1),
    ('55555555-5555-5555-5555-555555555502', 'BLK-1.2', 'Biokimia & Histologi Kedokteran', 5, 1),
    ('55555555-5555-5555-5555-555555555503', 'BLK-2.1', 'Patologi & Imunologi Dasar', 6, 2),
    ('55555555-5555-5555-5555-555555555504', 'BLK-3.1', 'Sistem Kardiovaskular & Respirasi', 6, 3)
ON CONFLICT (kode) DO NOTHING;

-- 7. Prasyarat Blok (BLK-2.1 butuh BLK-1.1; BLK-3.1 butuh BLK-2.1)
INSERT INTO blok_prasyarat (blok_id, prasyarat_blok_id) VALUES
    ('55555555-5555-5555-5555-555555555503', '55555555-5555-5555-5555-555555555501'),
    ('55555555-5555-5555-5555-555555555504', '55555555-5555-5555-5555-555555555503')
ON CONFLICT DO NOTHING;

-- 8. Komponen Penilaian Blok (Total Bobot = 100.00%, OSCE min 70.00)
INSERT INTO blok_komponen (blok_id, nama_komponen, bobot, nilai_minimal_lulus, is_wajib) VALUES
    -- BLK-1.1
    ('55555555-5555-5555-5555-555555555501', 'MCQ', 40.00, 60.00, true),
    ('55555555-5555-5555-5555-555555555501', 'PBL', 20.00, 60.00, true),
    ('55555555-5555-5555-5555-555555555501', 'Skills_Lab', 15.00, 60.00, true),
    ('55555555-5555-5555-5555-555555555501', 'OSCE', 25.00, 70.00, true),
    -- BLK-1.2
    ('55555555-5555-5555-5555-555555555502', 'MCQ', 50.00, 60.00, true),
    ('55555555-5555-5555-5555-555555555502', 'PBL', 25.00, 60.00, true),
    ('55555555-5555-5555-5555-555555555502', 'OSCE', 25.00, 70.00, true),
    -- BLK-2.1
    ('55555555-5555-5555-5555-555555555503', 'MCQ', 40.00, 60.00, true),
    ('55555555-5555-5555-5555-555555555503', 'PBL', 20.00, 60.00, true),
    ('55555555-5555-5555-5555-555555555503', 'Skills_Lab', 15.00, 60.00, true),
    ('55555555-5555-5555-5555-555555555503', 'OSCE', 25.00, 70.00, true),
    -- BLK-3.1
    ('55555555-5555-5555-5555-555555555504', 'MCQ', 40.00, 60.00, true),
    ('55555555-5555-5555-5555-555555555504', 'PBL', 20.00, 60.00, true),
    ('55555555-5555-5555-5555-555555555504', 'Skills_Lab', 15.00, 60.00, true),
    ('55555555-5555-5555-5555-555555555504', 'OSCE', 25.00, 70.00, true)
ON CONFLICT (blok_id, nama_komponen) DO NOTHING;

-- 9. Penugasan Dosen pada Tahun Akademik Aktif
INSERT INTO blok_dosen (blok_id, dosen_id, tahun_akademik_id) VALUES
    ('55555555-5555-5555-5555-555555555501', '22222222-2222-2222-2222-222222222201', '44444444-4444-4444-4444-444444444402'),
    ('55555555-5555-5555-5555-555555555503', '22222222-2222-2222-2222-222222222201', '44444444-4444-4444-4444-444444444402')
ON CONFLICT DO NOTHING;

-- 10. Level 4A: Master Rumah Sakit, Departemen Klinik, Periode Rotasi, & Kapasitas
INSERT INTO rumah_sakit (id, kode, nama, kota) VALUES
    ('66666666-6666-6666-6666-666666666601', 'RS-KRD', 'RSUP Dr. Kariadi', 'Semarang'),
    ('66666666-6666-6666-6666-666666666602', 'RS-TGR', 'RSUD Tugurejo', 'Semarang'),
    ('66666666-6666-6666-6666-666666666603', 'RS-KTS', 'RSUD K.R.M.T. Wongsonegoro', 'Semarang')
ON CONFLICT (kode) DO NOTHING;

INSERT INTO departemen_klinik (id, kode, nama, durasi_minggu, wajib) VALUES
    ('77777777-7777-7777-7777-777777777701', 'DEPT-IPD', 'Ilmu Penyakit Dalam', 10, true),
    ('77777777-7777-7777-7777-777777777702', 'DEPT-BDH', 'Ilmu Bedah', 10, true),
    ('77777777-7777-7777-7777-777777777703', 'DEPT-IKA', 'Ilmu Kesehatan Anak', 8, true),
    ('77777777-7777-7777-7777-777777777704', 'DEPT-OBG', 'Obstetri & Ginekologi', 8, true)
ON CONFLICT (kode) DO NOTHING;

INSERT INTO periode_rotasi (id, nama_periode, tanggal_mulai, tanggal_selesai) VALUES
    ('88888888-8888-8888-8888-888888888801', 'Rotasi Gelombang 1', '2026-09-01', '2026-11-10'),
    ('88888888-8888-8888-8888-888888888802', 'Rotasi Gelombang 2', '2026-11-16', '2027-01-25'),
    ('88888888-8888-8888-8888-888888888803', 'Rotasi Gelombang 3', '2027-02-01', '2027-04-12'),
    ('88888888-8888-8888-8888-888888888804', 'Rotasi Gelombang 4', '2027-04-19', '2027-06-28')
ON CONFLICT DO NOTHING;

INSERT INTO kapasitas_rotasi (departemen_id, rumah_sakit_id, periode_id, kuota)
SELECT d.id, r.id, p.id, 3
FROM departemen_klinik d
CROSS JOIN rumah_sakit r
CROSS JOIN periode_rotasi p
ON CONFLICT (departemen_id, rumah_sakit_id, periode_id) DO NOTHING;
