package domain

import (
	"context"

	"github.com/google/uuid"
)

type PaginatedResult[T any] struct {
	Items      []T `json:"items"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

type MahasiswaFilter struct {
	Page     int
	Limit    int
	Search   string
	Status   string
	Angkatan *int
}

type CreateMahasiswaInput struct {
	NIM      string          `json:"nim"`
	Nama     string          `json:"nama"`
	Email    string          `json:"email"`
	Angkatan int             `json:"angkatan"`
	Status   StatusMahasiswa `json:"status"`
}

type UpdateMahasiswaInput struct {
	NIM      string          `json:"nim"`
	Nama     string          `json:"nama"`
	Email    string          `json:"email"`
	Angkatan int             `json:"angkatan"`
	Status   StatusMahasiswa `json:"status"`
}

type DosenFilter struct {
	Page   int
	Limit  int
	Search string
}

type UpsertDosenInput struct {
	NIP   string `json:"nip"`
	Nama  string `json:"nama"`
	Email string `json:"email"`
}

type TahunAkademikFilter struct {
	Page    int
	Limit   int
	Search  string
	IsAktif *bool
}

type UpsertTahunAkademikInput struct {
	Kode           string `json:"kode"`
	TahunMulai     int    `json:"tahun_mulai"`
	TahunSelesai   int    `json:"tahun_selesai"`
	Semester       int    `json:"semester"`
	TanggalMulai   string `json:"tanggal_mulai"`
	TanggalSelesai string `json:"tanggal_selesai"`
	IsAktif        bool   `json:"is_aktif"`
}

type BlokFilter struct {
	Page     int
	Limit    int
	Search   string
	Semester *int
}

type BlokSummary struct {
	ID       uuid.UUID `json:"id"`
	Kode     string    `json:"kode"`
	Nama     string    `json:"nama"`
	SKS      int       `json:"sks"`
	Semester int       `json:"semester"`
}

type KomponenInput struct {
	NamaKomponen      JenisKomponen `json:"nama_komponen"`
	Bobot             float64       `json:"bobot"`
	NilaiMinimalLulus *float64      `json:"nilai_minimal_lulus"`
	IsWajib           *bool         `json:"is_wajib"`
}

type UpsertBlokInput struct {
	Kode         string          `json:"kode"`
	Nama         string          `json:"nama"`
	SKS          int             `json:"sks"`
	Semester     int             `json:"semester"`
	PrasyaratIDs []uuid.UUID     `json:"prasyarat_ids"`
	Komponen     []KomponenInput `json:"komponen"`
}

type MahasiswaRepository interface {
	List(ctx context.Context, filter MahasiswaFilter) (PaginatedResult[Mahasiswa], error)
	GetByID(ctx context.Context, id uuid.UUID) (*Mahasiswa, error)
	Create(ctx context.Context, input CreateMahasiswaInput) (*Mahasiswa, error)
	Update(ctx context.Context, id uuid.UUID, input UpdateMahasiswaInput) (*Mahasiswa, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type DosenRepository interface {
	List(ctx context.Context, filter DosenFilter) (PaginatedResult[Dosen], error)
	GetByID(ctx context.Context, id uuid.UUID) (*Dosen, error)
	Create(ctx context.Context, input UpsertDosenInput) (*Dosen, error)
	Update(ctx context.Context, id uuid.UUID, input UpsertDosenInput) (*Dosen, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type TahunAkademikRepository interface {
	List(ctx context.Context, filter TahunAkademikFilter) (PaginatedResult[TahunAkademik], error)
	GetByID(ctx context.Context, id uuid.UUID) (*TahunAkademik, error)
	Create(ctx context.Context, input TahunAkademik) (*TahunAkademik, error)
	Update(ctx context.Context, id uuid.UUID, input TahunAkademik) (*TahunAkademik, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type BlokRepository interface {
	List(ctx context.Context, filter BlokFilter) (PaginatedResult[Blok], error)
	GetByID(ctx context.Context, id uuid.UUID) (*Blok, error)
	ExistsAll(ctx context.Context, ids []uuid.UUID) (bool, error)
	GetPrerequisiteGraph(ctx context.Context) (map[uuid.UUID][]uuid.UUID, error)
	CreateWithDetails(ctx context.Context, blok Blok, komponen []BlokKomponen, prasyaratIDs []uuid.UUID) (*Blok, error)
	UpdateWithDetails(ctx context.Context, id uuid.UUID, blok Blok, komponen []BlokKomponen, prasyaratIDs []uuid.UUID) (*Blok, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
