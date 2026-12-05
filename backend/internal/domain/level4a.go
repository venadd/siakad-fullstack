package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type UpsertRumahSakitInput struct {
	Kode string `json:"kode"`
	Nama string `json:"nama"`
	Kota string `json:"kota"`
}

type UpsertDepartemenKlinikInput struct {
	Kode         string `json:"kode"`
	Nama         string `json:"nama"`
	DurasiMinggu int    `json:"durasi_minggu"`
	Wajib        bool   `json:"wajib"`
}

type UpsertPeriodeRotasiInput struct {
	NamaPeriode    string `json:"nama_periode"`
	TanggalMulai   string `json:"tanggal_mulai"`
	TanggalSelesai string `json:"tanggal_selesai"`
}

type UpsertKapasitasRotasiInput struct {
	DepartemenID uuid.UUID `json:"departemen_id"`
	RumahSakitID uuid.UUID `json:"rumah_sakit_id"`
	PeriodeID    uuid.UUID `json:"periode_id"`
	Kuota        int       `json:"kuota"`
}

type KapasitasRotasiDetail struct {
	ID             uuid.UUID `json:"id"`
	DepartemenID   uuid.UUID `json:"departemen_id"`
	DepartemenKode string    `json:"departemen_kode"`
	DepartemenNama string    `json:"departemen_nama"`
	RumahSakitID   uuid.UUID `json:"rumah_sakit_id"`
	RumahSakitKode string    `json:"rumah_sakit_kode"`
	RumahSakitNama string    `json:"rumah_sakit_nama"`
	PeriodeID      uuid.UUID `json:"periode_id"`
	PeriodeNama    string    `json:"periode_nama"`
	Kuota          int       `json:"kuota"`
}

type KoasMasterResponse struct {
	RumahSakit []RumahSakit            `json:"rumah_sakit"`
	Departemen []DepartemenKlinik      `json:"departemen"`
	Periode    []PeriodeRotasi         `json:"periode"`
	Kapasitas  []KapasitasRotasiDetail `json:"kapasitas"`
}

type GenerateKoasInput struct {
	Angkatan   int         `json:"angkatan"`
	PeriodeIDs []uuid.UUID `json:"periode_ids"`
}

type JadwalRotasiKoasDetail struct {
	ID             uuid.UUID `json:"id"`
	MahasiswaID    uuid.UUID `json:"mahasiswa_id"`
	MahasiswaNIM   string    `json:"mahasiswa_nim"`
	MahasiswaNama  string    `json:"mahasiswa_nama"`
	Angkatan       int       `json:"angkatan"`
	DepartemenID   uuid.UUID `json:"departemen_id"`
	DepartemenKode string    `json:"departemen_kode"`
	DepartemenNama string    `json:"departemen_nama"`
	RumahSakitID   uuid.UUID `json:"rumah_sakit_id"`
	RumahSakitKode string    `json:"rumah_sakit_kode"`
	RumahSakitNama string    `json:"rumah_sakit_nama"`
	PeriodeID      uuid.UUID `json:"periode_id"`
	PeriodeNama    string    `json:"periode_nama"`
	TanggalMulai   time.Time `json:"tanggal_mulai"`
	TanggalSelesai time.Time `json:"tanggal_selesai"`
	CreatedAt      time.Time `json:"created_at"`
}

type GenerateKoasResponse struct {
	Angkatan        int                      `json:"angkatan"`
	JumlahMahasiswa int                      `json:"jumlah_mahasiswa"`
	JumlahJadwal    int                      `json:"jumlah_jadwal"`
	Jadwal          []JadwalRotasiKoasDetail `json:"jadwal"`
}

type KoasJadwalFilter struct {
	Angkatan     *int
	MahasiswaID  *uuid.UUID
	RumahSakitID *uuid.UUID
	PeriodeID    *uuid.UUID
}

// KoasTxRepository abstracts transactional operations for generating Koas rotations.
type KoasTxRepository interface {
	ListActiveMahasiswaByAngkatan(ctx context.Context, angkatan int) ([]Mahasiswa, error)
	ListMandatoryDepartemen(ctx context.Context) ([]DepartemenKlinik, error)
	ListPeriodeByIDs(ctx context.Context, ids []uuid.UUID) ([]PeriodeRotasi, error)
	ListAllRumahSakit(ctx context.Context) ([]RumahSakit, error)
	ListKapasitasByPeriodes(ctx context.Context, periodeIDs []uuid.UUID) ([]KapasitasRotasi, error)
	DeleteJadwalByMahasiswaIDs(ctx context.Context, mahasiswaIDs []uuid.UUID) error
	InsertJadwalBatch(ctx context.Context, entries []JadwalRotasiKoas) error
}

type KoasRepository interface {
	RunInTx(ctx context.Context, fn func(txRepo KoasTxRepository) error) error
	GetMasterData(ctx context.Context) (*KoasMasterResponse, error)

	// Rumah Sakit CRUD
	ListRumahSakit(ctx context.Context) ([]RumahSakit, error)
	CreateRumahSakit(ctx context.Context, input UpsertRumahSakitInput) (*RumahSakit, error)
	UpdateRumahSakit(ctx context.Context, id uuid.UUID, input UpsertRumahSakitInput) (*RumahSakit, error)
	DeleteRumahSakit(ctx context.Context, id uuid.UUID) error

	// Departemen Klinik CRUD
	ListDepartemen(ctx context.Context) ([]DepartemenKlinik, error)
	CreateDepartemen(ctx context.Context, input UpsertDepartemenKlinikInput) (*DepartemenKlinik, error)
	UpdateDepartemen(ctx context.Context, id uuid.UUID, input UpsertDepartemenKlinikInput) (*DepartemenKlinik, error)
	DeleteDepartemen(ctx context.Context, id uuid.UUID) error

	// Periode Rotasi CRUD
	ListPeriode(ctx context.Context) ([]PeriodeRotasi, error)
	CreatePeriode(ctx context.Context, p PeriodeRotasi) (*PeriodeRotasi, error)
	UpdatePeriode(ctx context.Context, id uuid.UUID, p PeriodeRotasi) (*PeriodeRotasi, error)
	DeletePeriode(ctx context.Context, id uuid.UUID) error

	// Kapasitas Rotasi CRUD
	ListKapasitas(ctx context.Context) ([]KapasitasRotasiDetail, error)
	UpsertKapasitas(ctx context.Context, input UpsertKapasitasRotasiInput) (*KapasitasRotasi, error)
	DeleteKapasitas(ctx context.Context, id uuid.UUID) error

	// Jadwal Query
	ListJadwal(ctx context.Context, filter KoasJadwalFilter) ([]JadwalRotasiKoasDetail, error)
}
