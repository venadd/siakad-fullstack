# Entity Relationship Diagram (`siakad_kedokteran`)

Diagram berikut merepresentasikan seluruh **18 tabel** pada skema DBML `siakad_kedokteran` yang mencakup Autentikasi, Master Data (Level 1), KRS Blok (Level 2), Penilaian & Transkrip (Level 3), dan Rotasi Koas (Level 4A).

```mermaid
erDiagram
    users ||--o{ refresh_tokens : "memiliki"
    users ||--o| mahasiswa : "akun login"
    users ||--o| dosen : "akun login"
    users ||--o{ audit_log_nilai : "mengubah"

    mahasiswa ||--o{ krs_blok : "mengambil"
    mahasiswa ||--o{ jadwal_rotasi_koas : "menjalani"

    tahun_akademik ||--o{ blok_dosen : "periode"
    tahun_akademik ||--o{ krs_blok : "periode"

    blok ||--o{ blok_komponen : "memiliki"
    blok ||--o{ blok_prasyarat : "butuh"
    blok ||--o{ blok_prasyarat : "menjadi prasyarat"
    blok ||--o{ blok_dosen : "diampu"
    blok ||--o{ krs_blok : "diambil"

    dosen ||--o{ blok_dosen : "mengampu"

    krs_blok ||--o{ nilai_komponen : "dinilai"
    blok_komponen ||--o{ nilai_komponen : "komponen"
    nilai_komponen ||--o{ audit_log_nilai : "riwayat"

    departemen_klinik ||--o{ kapasitas_rotasi : "kuota"
    rumah_sakit ||--o{ kapasitas_rotasi : "lokasi"
    periode_rotasi ||--o{ kapasitas_rotasi : "gelombang"

    departemen_klinik ||--o{ jadwal_rotasi_koas : "departemen"
    rumah_sakit ||--o{ jadwal_rotasi_koas : "rumah sakit"
    periode_rotasi ||--o{ jadwal_rotasi_koas : "periode"

    users {
        uuid id PK
        varchar email UK
        text password_hash
        user_role role
    }

    refresh_tokens {
        uuid id PK
        uuid user_id FK
        text token_hash UK
        timestamptz expires_at
        boolean revoked
    }

    mahasiswa {
        uuid id PK
        uuid user_id FK
        varchar nim UK
        varchar nama
        varchar email UK
        int angkatan
        status_mahasiswa status
    }

    dosen {
        uuid id PK
        uuid user_id FK
        varchar nip UK
        varchar nama
        varchar email UK
    }

    tahun_akademik {
        uuid id PK
        varchar kode UK
        int tahun_mulai
        int tahun_selesai
        int semester
        date tanggal_mulai
        date tanggal_selesai
        boolean is_aktif
    }

    blok {
        uuid id PK
        varchar kode UK
        varchar nama
        int sks
        int semester
    }

    blok_prasyarat {
        uuid blok_id PK,FK
        uuid prasyarat_blok_id PK,FK
    }

    blok_komponen {
        uuid id PK
        uuid blok_id FK
        jenis_komponen nama_komponen
        numeric bobot
        numeric nilai_minimal_lulus
        boolean is_wajib
    }

    blok_dosen {
        uuid blok_id PK,FK
        uuid dosen_id PK,FK
        uuid tahun_akademik_id PK,FK
    }

    krs_blok {
        uuid id PK
        uuid mahasiswa_id FK
        uuid blok_id FK
        uuid tahun_akademik_id FK
        int semester_ambil
        int attempt_ke
        numeric nilai_akhir
        varchar nilai_huruf
        status_kelulusan status
        boolean is_locked
        int version
    }

    nilai_komponen {
        uuid id PK
        uuid krs_blok_id FK
        uuid blok_komponen_id FK
        numeric nilai_awal
        numeric nilai_remedial
        numeric nilai_efektif
        int version
    }

    audit_log_nilai {
        uuid id PK
        uuid nilai_komponen_id FK
        uuid diubah_oleh FK
        jenis_perubahan_nilai jenis_perubahan
        numeric nilai_lama
        numeric nilai_baru
        text alasan
    }

    konversi_nilai {
        uuid id PK
        varchar nilai_huruf UK
        numeric nilai_minimum UK
        numeric bobot_ipk
    }

    rumah_sakit {
        uuid id PK
        varchar kode UK
        varchar nama
        varchar kota
    }

    departemen_klinik {
        uuid id PK
        varchar kode UK
        varchar nama
        int durasi_minggu
        boolean wajib
    }

    periode_rotasi {
        uuid id PK
        varchar nama_periode
        date tanggal_mulai
        date tanggal_selesai
    }

    kapasitas_rotasi {
        uuid id PK
        uuid departemen_id FK
        uuid rumah_sakit_id FK
        uuid periode_id FK
        int kuota
    }

    jadwal_rotasi_koas {
        uuid id PK
        uuid mahasiswa_id FK
        uuid departemen_id FK
        uuid rumah_sakit_id FK
        uuid periode_id FK
    }
```
