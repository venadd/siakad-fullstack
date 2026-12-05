package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserRole string

const (
	RoleAdminAkademik UserRole = "admin_akademik"
	RoleDosen         UserRole = "dosen"
	RoleMahasiswa     UserRole = "mahasiswa"
)

type StatusMahasiswa string

const (
	StatusAktif   StatusMahasiswa = "aktif"
	StatusCuti    StatusMahasiswa = "cuti"
	StatusLulus   StatusMahasiswa = "lulus"
	StatusDropout StatusMahasiswa = "dropout"
)

type JenisKomponen string

const (
	KomponenMCQ       JenisKomponen = "MCQ"
	KomponenPBL       JenisKomponen = "PBL"
	KomponenSkillsLab JenisKomponen = "Skills_Lab"
	KomponenOSCE      JenisKomponen = "OSCE"
)

type StatusKelulusan string

const (
	KelulusanBelumDinilai StatusKelulusan = "BELUM_DINILAI"
	KelulusanLulus        StatusKelulusan = "LULUS"
	KelulusanTidakLulus   StatusKelulusan = "TIDAK_LULUS"
)

type JenisPerubahanNilai string

const (
	PerubahanInputNilai    JenisPerubahanNilai = "INPUT_NILAI"
	PerubahanUpdateNilai   JenisPerubahanNilai = "UPDATE_NILAI"
	PerubahanInputRemedial JenisPerubahanNilai = "INPUT_REMEDIAL"
	PerubahanAdminOverride JenisPerubahanNilai = "ADMIN_OVERRIDE"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         UserRole  `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Mahasiswa struct {
	ID        uuid.UUID       `json:"id"`
	UserID    *uuid.UUID      `json:"user_id,omitempty"`
	NIM       string          `json:"nim"`
	Nama      string          `json:"nama"`
	Email     string          `json:"email"`
	Angkatan  int             `json:"angkatan"`
	Status    StatusMahasiswa `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type Dosen struct {
	ID        uuid.UUID  `json:"id"`
	UserID    *uuid.UUID `json:"user_id,omitempty"`
	NIP       string     `json:"nip"`
	Nama      string     `json:"nama"`
	Email     string     `json:"email"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type TahunAkademik struct {
	ID             uuid.UUID `json:"id"`
	Kode           string    `json:"kode"`
	TahunMulai     int       `json:"tahun_mulai"`
	TahunSelesai   int       `json:"tahun_selesai"`
	Semester       int       `json:"semester"`
	TanggalMulai   time.Time `json:"tanggal_mulai"`
	TanggalSelesai time.Time `json:"tanggal_selesai"`
	IsAktif        bool      `json:"is_aktif"`
	CreatedAt      time.Time `json:"created_at"`
}

type Blok struct {
	ID           uuid.UUID      `json:"id"`
	Kode         string         `json:"kode"`
	Nama         string         `json:"nama"`
	SKS          int            `json:"sks"`
	Semester     int            `json:"semester"`
	Komponen     []BlokKomponen `json:"komponen"`
	PrasyaratIDs []uuid.UUID    `json:"prasyarat_ids"`
	Prasyarat    []BlokSummary  `json:"prasyarat,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type BlokKomponen struct {
	ID                uuid.UUID     `json:"id"`
	BlokID            uuid.UUID     `json:"blok_id"`
	NamaKomponen      JenisKomponen `json:"nama_komponen"`
	Bobot             float64       `json:"bobot"`
	NilaiMinimalLulus float64       `json:"nilai_minimal_lulus"`
	IsWajib           bool          `json:"is_wajib"`
	CreatedAt         time.Time     `json:"created_at"`
}

type KrsBlok struct {
	ID              uuid.UUID       `json:"id"`
	MahasiswaID     uuid.UUID       `json:"mahasiswa_id"`
	BlokID          uuid.UUID       `json:"blok_id"`
	TahunAkademikID uuid.UUID       `json:"tahun_akademik_id"`
	SemesterAmbil   int             `json:"semester_ambil"`
	AttemptKe       int             `json:"attempt_ke"`
	NilaiAkhir      *float64        `json:"nilai_akhir,omitempty"`
	NilaiHuruf      *string         `json:"nilai_huruf,omitempty"`
	Status          StatusKelulusan `json:"status"`
	IsLocked        bool            `json:"is_locked"`
	Version         int             `json:"version"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type NilaiKomponen struct {
	ID             uuid.UUID `json:"id"`
	KrsBlokID      uuid.UUID `json:"krs_blok_id"`
	BlokKomponenID uuid.UUID `json:"blok_komponen_id"`
	NilaiAwal      *float64  `json:"nilai_awal,omitempty"`
	NilaiRemedial  *float64  `json:"nilai_remedial,omitempty"`
	NilaiEfektif   *float64  `json:"nilai_efektif,omitempty"`
	Version        int       `json:"version"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type AuditLogNilai struct {
	ID              uuid.UUID           `json:"id"`
	NilaiKomponenID uuid.UUID           `json:"nilai_komponen_id"`
	DiubahOleh      uuid.UUID           `json:"diubah_oleh"`
	JenisPerubahan  JenisPerubahanNilai `json:"jenis_perubahan"`
	NilaiLama       *float64            `json:"nilai_lama,omitempty"`
	NilaiBaru       float64             `json:"nilai_baru"`
	Alasan          *string             `json:"alasan,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
}

type KonversiNilai struct {
	ID           uuid.UUID `json:"id"`
	NilaiHuruf   string    `json:"nilai_huruf"`
	NilaiMinimum float64   `json:"nilai_minimum"`
	BobotIPK     float64   `json:"bobot_ipk"`
}

type RumahSakit struct {
	ID   uuid.UUID `json:"id"`
	Kode string    `json:"kode"`
	Nama string    `json:"nama"`
	Kota string    `json:"kota"`
}

type DepartemenKlinik struct {
	ID           uuid.UUID `json:"id"`
	Kode         string    `json:"kode"`
	Nama         string    `json:"nama"`
	DurasiMinggu int       `json:"durasi_minggu"`
	Wajib        bool      `json:"wajib"`
}

type PeriodeRotasi struct {
	ID             uuid.UUID `json:"id"`
	NamaPeriode    string    `json:"nama_periode"`
	TanggalMulai   time.Time `json:"tanggal_mulai"`
	TanggalSelesai time.Time `json:"tanggal_selesai"`
}

type KapasitasRotasi struct {
	ID           uuid.UUID `json:"id"`
	DepartemenID uuid.UUID `json:"departemen_id"`
	RumahSakitID uuid.UUID `json:"rumah_sakit_id"`
	PeriodeID    uuid.UUID `json:"periode_id"`
	Kuota        int       `json:"kuota"`
}

type JadwalRotasiKoas struct {
	ID           uuid.UUID `json:"id"`
	MahasiswaID  uuid.UUID `json:"mahasiswa_id"`
	DepartemenID uuid.UUID `json:"departemen_id"`
	RumahSakitID uuid.UUID `json:"rumah_sakit_id"`
	PeriodeID    uuid.UUID `json:"periode_id"`
	CreatedAt    time.Time `json:"created_at"`
}
