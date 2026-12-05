package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type fakeKrsTxRepo struct {
	mahasiswa      *domain.Mahasiswa
	blok           *domain.Blok
	tahunAkademik  *domain.TahunAkademik
	missingPrereqs []string
	attempts       []domain.KrsBlok
	currentSKS     int
}

func (f *fakeKrsTxRepo) GetMahasiswaForUpdate(_ context.Context, _ uuid.UUID) (*domain.Mahasiswa, error) {
	return f.mahasiswa, nil
}
func (f *fakeKrsTxRepo) GetBlokByID(_ context.Context, _ uuid.UUID) (*domain.Blok, error) {
	return f.blok, nil
}
func (f *fakeKrsTxRepo) GetTahunAkademikByID(_ context.Context, _ uuid.UUID) (*domain.TahunAkademik, error) {
	return f.tahunAkademik, nil
}
func (f *fakeKrsTxRepo) GetPrasyaratStatusForMahasiswa(_ context.Context, _, _ uuid.UUID) ([]string, error) {
	return f.missingPrereqs, nil
}
func (f *fakeKrsTxRepo) GetBlokAttempts(_ context.Context, _, _ uuid.UUID) ([]domain.KrsBlok, error) {
	return f.attempts, nil
}
func (f *fakeKrsTxRepo) GetTotalSKSInSemester(_ context.Context, _, _ uuid.UUID, _ int) (int, error) {
	return f.currentSKS, nil
}
func (f *fakeKrsTxRepo) InsertKrsBlok(_ context.Context, krs domain.KrsBlok) (*domain.KrsBlok, error) {
	krs.ID = uuid.New()
	krs.Status = domain.KelulusanBelumDinilai
	krs.Version = 1
	return &krs, nil
}

type fakeKrsRepo struct {
	txRepo *fakeKrsTxRepo
}

func (f *fakeKrsRepo) RunInTx(_ context.Context, fn func(txRepo domain.KrsTxRepository) error) error {
	return fn(f.txRepo)
}
func (f *fakeKrsRepo) ListByMahasiswa(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _ *int) ([]domain.KrsBlokDetail, error) {
	return nil, nil
}
func (f *fakeKrsRepo) GetPassedBlokIDs(_ context.Context, _ uuid.UUID) (map[uuid.UUID]bool, error) {
	return nil, nil
}
func (f *fakeKrsRepo) GetLatestAttemptMap(_ context.Context, _ uuid.UUID) (map[uuid.UUID]domain.KrsBlok, error) {
	return nil, nil
}

func TestKrsService_Register(t *testing.T) {
	mhsID := uuid.New()
	blokID := uuid.New()
	taID := uuid.New()

	tests := []struct {
		name            string
		statusMhs       domain.StatusMahasiswa
		blokSKS         int
		currentSKS      int
		missingPrereqs  []string
		attempts        []domain.KrsBlok
		wantErr         error
		wantAttemptKe   int
	}{
		{
			name:          "sukses registrasi pertama kali",
			statusMhs:     domain.StatusAktif,
			blokSKS:       6,
			currentSKS:    12,
			wantAttemptKe: 1,
		},
		{
			name:       "gagal mahasiswa status cuti",
			statusMhs:  domain.StatusCuti,
			blokSKS:    4,
			currentSKS: 0,
			wantErr:    domain.ErrBadRequest,
		},
		{
			name:       "gagal mahasiswa status lulus",
			statusMhs:  domain.StatusLulus,
			blokSKS:    4,
			currentSKS: 0,
			wantErr:    domain.ErrBadRequest,
		},
		{
			name:       "gagal mahasiswa status dropout",
			statusMhs:  domain.StatusDropout,
			blokSKS:    4,
			currentSKS: 0,
			wantErr:    domain.ErrBadRequest,
		},
		{
			name:       "gagal total SKS melebihi 24",
			statusMhs:  domain.StatusAktif,
			blokSKS:    6,
			currentSKS: 20,
			wantErr:    domain.ErrBadRequest,
		},
		{
			name:          "sukses total SKS tepat 24 (batas maksimal)",
			statusMhs:     domain.StatusAktif,
			blokSKS:       6,
			currentSKS:    18,
			wantAttemptKe: 1,
		},
		{
			name:           "gagal prasyarat blok belum diambil sama sekali",
			statusMhs:      domain.StatusAktif,
			blokSKS:        6,
			currentSKS:     6,
			missingPrereqs: []string{"BLK-1.1"},
			wantErr:        domain.ErrBadRequest,
		},
		{
			name:           "gagal prasyarat blok berstatus TIDAK_LULUS",
			statusMhs:      domain.StatusAktif,
			blokSKS:        6,
			currentSKS:     6,
			missingPrereqs: []string{"BLK-1.1"},
			wantErr:        domain.ErrBadRequest,
		},
		{
			name:       "gagal mengambil ulang blok yang sudah LULUS",
			statusMhs:  domain.StatusAktif,
			blokSKS:    6,
			currentSKS: 6,
			attempts: []domain.KrsBlok{
				{AttemptKe: 1, Status: domain.KelulusanLulus},
			},
			wantErr: domain.ErrBadRequest,
		},
		{
			name:       "gagal mengambil ulang blok yang masih BELUM_DINILAI",
			statusMhs:  domain.StatusAktif,
			blokSKS:    6,
			currentSKS: 6,
			attempts: []domain.KrsBlok{
				{AttemptKe: 1, Status: domain.KelulusanBelumDinilai},
			},
			wantErr: domain.ErrBadRequest,
		},
		{
			name:       "sukses mengambil ulang blok yang TIDAK_LULUS dengan attempt_ke = 2",
			statusMhs:  domain.StatusAktif,
			blokSKS:    6,
			currentSKS: 6,
			attempts: []domain.KrsBlok{
				{AttemptKe: 1, Status: domain.KelulusanTidakLulus},
			},
			wantAttemptKe: 2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			txFake := &fakeKrsTxRepo{
				mahasiswa:      &domain.Mahasiswa{ID: mhsID, Status: tc.statusMhs},
				blok:           &domain.Blok{ID: blokID, Kode: "BLK-2.1", SKS: tc.blokSKS},
				tahunAkademik:  &domain.TahunAkademik{ID: taID},
				missingPrereqs: tc.missingPrereqs,
				attempts:       tc.attempts,
				currentSKS:     tc.currentSKS,
			}
			svc := NewKrsService(&fakeKrsRepo{txRepo: txFake}, nil, nil, nil)

			got, err := svc.Register(context.Background(), domain.RegisterKrsInput{
				MahasiswaID:     mhsID,
				BlokID:          blokID,
				TahunAkademikID: taID,
				SemesterAmbil:   2,
			})

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.AttemptKe != tc.wantAttemptKe {
				t.Fatalf("expected attempt_ke=%d, got %d", tc.wantAttemptKe, got.AttemptKe)
			}
		})
	}
}
