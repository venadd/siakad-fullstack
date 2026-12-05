package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type RefreshToken struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	TokenHash string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	Revoked   bool      `json:"revoked"`
	CreatedAt time.Time `json:"created_at"`
}

type AuthUserProfile struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	Role        UserRole   `json:"role"`
	MahasiswaID *uuid.UUID `json:"mahasiswa_id,omitempty"`
	DosenID     *uuid.UUID `json:"dosen_id,omitempty"`
	Nama        string     `json:"nama"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RefreshInput struct {
	RefreshToken string `json:"refresh_token"`
}

type AuthTokenPair struct {
	AccessToken      string          `json:"access_token"`
	RefreshToken     string          `json:"refresh_token"`
	ExpiresInSeconds int64           `json:"expires_in_seconds"`
	User             AuthUserProfile `json:"user"`
}

type AssignBlokDosenInput struct {
	DosenID         uuid.UUID `json:"dosen_id"`
	TahunAkademikID uuid.UUID `json:"tahun_akademik_id"`
}

type BlokDosenAssignment struct {
	BlokID            uuid.UUID `json:"blok_id"`
	BlokKode          string    `json:"blok_kode"`
	BlokNama          string    `json:"blok_nama"`
	SKS               int       `json:"sks"`
	Semester          int       `json:"semester"`
	DosenID           uuid.UUID `json:"dosen_id"`
	DosenNama         string    `json:"dosen_nama"`
	TahunAkademikID   uuid.UUID `json:"tahun_akademik_id"`
	TahunAkademikKode string    `json:"tahun_akademik_kode"`
}

type RegisterKrsInput struct {
	MahasiswaID     uuid.UUID `json:"mahasiswa_id"`
	BlokID          uuid.UUID `json:"blok_id"`
	TahunAkademikID uuid.UUID `json:"tahun_akademik_id"`
	SemesterAmbil   int       `json:"semester_ambil"`
}

type KrsBlokDetail struct {
	KrsBlok
	BlokKode          string `json:"blok_kode"`
	BlokNama          string `json:"blok_nama"`
	SKS               int    `json:"sks"`
	BlokSemester      int    `json:"blok_semester"`
	TahunAkademikKode string `json:"tahun_akademik_kode"`
	MahasiswaNIM      string `json:"mahasiswa_nim"`
	MahasiswaNama     string `json:"mahasiswa_nama"`
}

type AvailableBlokForKrs struct {
	Blok
	PrasyaratTerpenuhi bool     `json:"prasyarat_terpenuhi"`
	PrasyaratKurang    []string `json:"prasyarat_kurang"`
	SudahLulus         bool     `json:"sudah_lulus"`
	SedangDiambil      bool     `json:"sedang_diambil"`
	BisaAmbilUlang     bool     `json:"bisa_ambil_ulang"`
	AttemptBerikutnya  int      `json:"attempt_berikutnya"`
	BisaRegistrasi     bool     `json:"bisa_registrasi"`
	AlasanBlokir       string   `json:"alasan_blokir,omitempty"`
}

type KrsOverview struct {
	Mahasiswa       Mahasiswa             `json:"mahasiswa"`
	TahunAkademik   TahunAkademik         `json:"tahun_akademik"`
	TotalSksDiambil int                   `json:"total_sks_diambil"`
	MaxSks          int                   `json:"max_sks"`
	SisaSks         int                   `json:"sisa_sks"`
	DaftarKrs       []KrsBlokDetail       `json:"daftar_krs"`
	BlokTersedia    []AvailableBlokForKrs `json:"blok_tersedia"`
}

type AuthRepository interface {
	FindUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserProfileByID(ctx context.Context, userID uuid.UUID) (*AuthUserProfile, error)
	StoreRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error
	RotateRefreshToken(ctx context.Context, oldHash, newHash string, newExpiresAt time.Time) (*AuthUserProfile, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
}

type BlokDosenRepository interface {
	Assign(ctx context.Context, blokID, dosenID, tahunAkademikID uuid.UUID) error
	ListByDosen(ctx context.Context, dosenID *uuid.UUID, tahunAkademikID *uuid.UUID) ([]BlokDosenAssignment, error)
	IsDosenAssigned(ctx context.Context, dosenID, blokID, tahunAkademikID uuid.UUID) (bool, error)
}

// KrsTxRepository abstracts transactional operations for KRS registration so service rules can be unit-tested cleanly.
type KrsTxRepository interface {
	GetMahasiswaForUpdate(ctx context.Context, id uuid.UUID) (*Mahasiswa, error)
	GetBlokByID(ctx context.Context, id uuid.UUID) (*Blok, error)
	GetTahunAkademikByID(ctx context.Context, id uuid.UUID) (*TahunAkademik, error)
	GetPrasyaratStatusForMahasiswa(ctx context.Context, mahasiswaID, blokID uuid.UUID) ([]string, error)
	GetBlokAttempts(ctx context.Context, mahasiswaID, blokID uuid.UUID) ([]KrsBlok, error)
	GetTotalSKSInSemester(ctx context.Context, mahasiswaID, tahunAkademikID uuid.UUID, semesterAmbil int) (int, error)
	InsertKrsBlok(ctx context.Context, krs KrsBlok) (*KrsBlok, error)
}

type KrsRepository interface {
	RunInTx(ctx context.Context, fn func(txRepo KrsTxRepository) error) error
	ListByMahasiswa(ctx context.Context, mahasiswaID uuid.UUID, tahunAkademikID *uuid.UUID, semesterAmbil *int) ([]KrsBlokDetail, error)
	GetPassedBlokIDs(ctx context.Context, mahasiswaID uuid.UUID) (map[uuid.UUID]bool, error)
	GetLatestAttemptMap(ctx context.Context, mahasiswaID uuid.UUID) (map[uuid.UUID]KrsBlok, error)
}
