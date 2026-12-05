package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type InputNilaiRequest struct {
	BlokKomponenID uuid.UUID `json:"blok_komponen_id"`
	Tipe           string    `json:"tipe"` // "awal" | "remedial"
	Nilai          float64   `json:"nilai"`
	Version        *int      `json:"version,omitempty"`
	Alasan         string    `json:"alasan,omitempty"`
}

type LockNilaiRequest struct {
	Version int `json:"version"`
}

type KomponenNilaiDetail struct {
	BlokKomponenID    uuid.UUID     `json:"blok_komponen_id"`
	NamaKomponen      JenisKomponen `json:"nama_komponen"`
	Bobot             float64       `json:"bobot"`
	NilaiMinimalLulus float64       `json:"nilai_minimal_lulus"`
	IsWajib           bool          `json:"is_wajib"`
	NilaiKomponenID   *uuid.UUID    `json:"nilai_komponen_id,omitempty"`
	NilaiAwal         *float64      `json:"nilai_awal,omitempty"`
	NilaiRemedial     *float64      `json:"nilai_remedial,omitempty"`
	NilaiEfektif      *float64      `json:"nilai_efektif,omitempty"`
	Version           int           `json:"version"`
}

type PesertaBlokRow struct {
	KrsBlokID     uuid.UUID             `json:"krs_blok_id"`
	MahasiswaID   uuid.UUID             `json:"mahasiswa_id"`
	NIM           string                `json:"nim"`
	Nama          string                `json:"nama"`
	AttemptKe     int                   `json:"attempt_ke"`
	SemesterAmbil int                   `json:"semester_ambil"`
	NilaiAkhir    *float64              `json:"nilai_akhir,omitempty"`
	NilaiHuruf    *string               `json:"nilai_huruf,omitempty"`
	Status        StatusKelulusan       `json:"status"`
	IsLocked      bool                  `json:"is_locked"`
	KrsVersion    int                   `json:"krs_version"`
	KomponenNilai []KomponenNilaiDetail `json:"komponen_nilai"`
}

type PesertaBlokResponse struct {
	Blok            Blok             `json:"blok"`
	TahunAkademik   TahunAkademik    `json:"tahun_akademik"`
	Peserta         []PesertaBlokRow `json:"peserta"`
}

type AuditLogDetail struct {
	ID              uuid.UUID           `json:"id"`
	NilaiKomponenID uuid.UUID           `json:"nilai_komponen_id"`
	NamaKomponen    JenisKomponen       `json:"nama_komponen"`
	DiubahOleh      uuid.UUID           `json:"diubah_oleh"`
	DiubahOlehEmail string              `json:"diubah_oleh_email"`
	JenisPerubahan  JenisPerubahanNilai `json:"jenis_perubahan"`
	NilaiLama       *float64            `json:"nilai_lama,omitempty"`
	NilaiBaru       float64             `json:"nilai_baru"`
	Alasan          *string             `json:"alasan,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
}

type TranskripBlok struct {
	KrsBlokID  uuid.UUID             `json:"krs_blok_id"`
	BlokID     uuid.UUID             `json:"blok_id"`
	Kode       string                `json:"kode"`
	Nama       string                `json:"nama"`
	SKS        int                   `json:"sks"`
	AttemptKe  int                   `json:"attempt_ke"`
	NilaiAkhir *float64              `json:"nilai_akhir,omitempty"`
	NilaiHuruf *string               `json:"nilai_huruf,omitempty"`
	BobotIPK   *float64              `json:"bobot_ipk,omitempty"`
	Status     StatusKelulusan       `json:"status"`
	IsLocked   bool                  `json:"is_locked"`
	Komponen   []KomponenNilaiDetail `json:"komponen"`
}

type TranskripSemester struct {
	TahunAkademikID   uuid.UUID       `json:"tahun_akademik_id"`
	TahunAkademikKode string          `json:"tahun_akademik_kode"`
	SemesterAmbil     int             `json:"semester_ambil"`
	IPS               float64         `json:"ips"`
	TotalSks          int             `json:"total_sks"`
	BlokList          []TranskripBlok `json:"blok_list"`
}

type TranskripResponse struct {
	Mahasiswa         Mahasiswa           `json:"mahasiswa"`
	IPK               float64             `json:"ipk"`
	TotalSksLulus     int                 `json:"total_sks_lulus"`
	TotalSksKumulatif int                 `json:"total_sks_kumulatif"`
	SemesterList      []TranskripSemester `json:"semester_list"`
}

// NilaiTxRepository abstracts transactional persistence for grading, locking, and audit logging.
type NilaiTxRepository interface {
	GetKrsBlokForUpdate(ctx context.Context, krsBlokID uuid.UUID) (*KrsBlok, error)
	GetBlokKomponenList(ctx context.Context, blokID uuid.UUID) ([]BlokKomponen, error)
	GetNilaiKomponenMap(ctx context.Context, krsBlokID uuid.UUID) (map[uuid.UUID]NilaiKomponen, error)
	InsertNilaiKomponen(ctx context.Context, nk NilaiKomponen) (*NilaiKomponen, error)
	UpdateNilaiKomponenWithVersion(ctx context.Context, nk NilaiKomponen, expectedVersion int) (*NilaiKomponen, error)
	InsertAuditLog(ctx context.Context, logEntry AuditLogNilai) error
	ListKonversiNilai(ctx context.Context) ([]KonversiNilai, error)
	UpdateKrsBlokGrading(ctx context.Context, krsBlokID uuid.UUID, nilaiAkhir *float64, nilaiHuruf *string, status StatusKelulusan) (*KrsBlok, error)
	LockKrsBlok(ctx context.Context, krsBlokID uuid.UUID, expectedVersion int) (*KrsBlok, error)
}

type NilaiRepository interface {
	RunInTx(ctx context.Context, fn func(txRepo NilaiTxRepository) error) error
	GetPesertaByBlokAndTA(ctx context.Context, blokID, tahunAkademikID uuid.UUID) ([]PesertaBlokRow, error)
	GetKrsBlokBasic(ctx context.Context, krsBlokID uuid.UUID) (*KrsBlok, error)
	ListAuditLogsByKrsBlok(ctx context.Context, krsBlokID uuid.UUID) ([]AuditLogDetail, error)
}

type TranskripRepository interface {
	GetTranskripRecords(ctx context.Context, mahasiswaID uuid.UUID) ([]KrsBlokDetail, map[uuid.UUID][]KomponenNilaiDetail, []KonversiNilai, error)
}
