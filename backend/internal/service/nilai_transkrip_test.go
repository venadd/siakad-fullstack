package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/middleware"
)

type fakeBlokDosenRepo struct {
	assigned bool
}

func (f *fakeBlokDosenRepo) Assign(_ context.Context, _, _, _ uuid.UUID) error { return nil }
func (f *fakeBlokDosenRepo) ListByDosen(_ context.Context, _, _ *uuid.UUID) ([]domain.BlokDosenAssignment, error) {
	return nil, nil
}
func (f *fakeBlokDosenRepo) IsDosenAssigned(_ context.Context, _, _, _ uuid.UUID) (bool, error) {
	return f.assigned, nil
}

type fakeNilaiTxRepo struct {
	krs          *domain.KrsBlok
	komponenList []domain.BlokKomponen
	nilaiMap     map[uuid.UUID]domain.NilaiKomponen
	auditLogs    []domain.AuditLogNilai
	konversi     []domain.KonversiNilai
}

func (f *fakeNilaiTxRepo) GetKrsBlokForUpdate(_ context.Context, _ uuid.UUID) (*domain.KrsBlok, error) {
	return f.krs, nil
}
func (f *fakeNilaiTxRepo) GetBlokKomponenList(_ context.Context, _ uuid.UUID) ([]domain.BlokKomponen, error) {
	return f.komponenList, nil
}
func (f *fakeNilaiTxRepo) GetNilaiKomponenMap(_ context.Context, _ uuid.UUID) (map[uuid.UUID]domain.NilaiKomponen, error) {
	return f.nilaiMap, nil
}
func (f *fakeNilaiTxRepo) InsertNilaiKomponen(_ context.Context, nk domain.NilaiKomponen) (*domain.NilaiKomponen, error) {
	nk.ID = uuid.New()
	nk.Version = 1
	return &nk, nil
}
func (f *fakeNilaiTxRepo) UpdateNilaiKomponenWithVersion(_ context.Context, nk domain.NilaiKomponen, expectedVersion int) (*domain.NilaiKomponen, error) {
	existing, ok := f.nilaiMap[nk.BlokKomponenID]
	if !ok || existing.Version != expectedVersion {
		return nil, domain.ErrConflict
	}
	nk.Version = existing.Version + 1
	return &nk, nil
}
func (f *fakeNilaiTxRepo) InsertAuditLog(_ context.Context, entry domain.AuditLogNilai) error {
	f.auditLogs = append(f.auditLogs, entry)
	return nil
}
func (f *fakeNilaiTxRepo) ListKonversiNilai(_ context.Context) ([]domain.KonversiNilai, error) {
	return f.konversi, nil
}
func (f *fakeNilaiTxRepo) UpdateKrsBlokGrading(_ context.Context, _ uuid.UUID, nilaiAkhir *float64, nilaiHuruf *string, status domain.StatusKelulusan) (*domain.KrsBlok, error) {
	f.krs.NilaiAkhir = nilaiAkhir
	f.krs.NilaiHuruf = nilaiHuruf
	f.krs.Status = status
	f.krs.Version++
	return f.krs, nil
}
func (f *fakeNilaiTxRepo) LockKrsBlok(_ context.Context, _ uuid.UUID, expectedVersion int) (*domain.KrsBlok, error) {
	if f.krs.Version != expectedVersion {
		return nil, domain.ErrConflict
	}
	f.krs.IsLocked = true
	f.krs.Version++
	return f.krs, nil
}

type fakeNilaiRepo struct {
	txRepo *fakeNilaiTxRepo
}

func (f *fakeNilaiRepo) RunInTx(_ context.Context, fn func(txRepo domain.NilaiTxRepository) error) error {
	return fn(f.txRepo)
}
func (f *fakeNilaiRepo) GetPesertaByBlokAndTA(_ context.Context, _, _ uuid.UUID) ([]domain.PesertaBlokRow, error) {
	return nil, nil
}
func (f *fakeNilaiRepo) GetKrsBlokBasic(_ context.Context, _ uuid.UUID) (*domain.KrsBlok, error) {
	return f.txRepo.krs, nil
}
func (f *fakeNilaiRepo) ListAuditLogsByKrsBlok(_ context.Context, _ uuid.UUID) ([]domain.AuditLogDetail, error) {
	return nil, nil
}

func defaultKonversi() []domain.KonversiNilai {
	return []domain.KonversiNilai{
		{NilaiHuruf: "A", NilaiMinimum: 80, BobotIPK: 4.0},
		{NilaiHuruf: "B+", NilaiMinimum: 75, BobotIPK: 3.5},
		{NilaiHuruf: "B", NilaiMinimum: 70, BobotIPK: 3.0},
		{NilaiHuruf: "C+", NilaiMinimum: 65, BobotIPK: 2.5},
		{NilaiHuruf: "C", NilaiMinimum: 60, BobotIPK: 2.0},
		{NilaiHuruf: "D", NilaiMinimum: 50, BobotIPK: 1.0},
		{NilaiHuruf: "E", NilaiMinimum: 0, BobotIPK: 0.0},
	}
}

func TestNilaiService_MedicalGradingRules(t *testing.T) {
	blokID := uuid.New()
	taID := uuid.New()
	krsID := uuid.New()
	dosenID := uuid.New()
	adminID := uuid.New()
	mcqID := uuid.New()
	osceID := uuid.New()

	komps := []domain.BlokKomponen{
		{ID: mcqID, BlokID: blokID, NamaKomponen: domain.KomponenMCQ, Bobot: 70, NilaiMinimalLulus: 60, IsWajib: true},
		{ID: osceID, BlokID: blokID, NamaKomponen: domain.KomponenOSCE, Bobot: 30, NilaiMinimalLulus: 70, IsWajib: true},
	}

	t.Run("gagal akses dosen yang bukan pengampu blok tersebut (403 Forbidden)", func(t *testing.T) {
		txRepo := &fakeNilaiTxRepo{
			krs:          &domain.KrsBlok{ID: krsID, BlokID: blokID, TahunAkademikID: taID, Version: 1},
			komponenList: komps,
			nilaiMap:     map[uuid.UUID]domain.NilaiKomponen{},
			konversi:     defaultKonversi(),
		}
		svc := NewNilaiService(&fakeNilaiRepo{txRepo: txRepo}, nil, nil, &fakeBlokDosenRepo{assigned: false})
		nonAssignedDosen := middleware.Actor{UserID: uuid.New(), Role: domain.RoleDosen, DosenID: &dosenID}

		if _, err := svc.InputOrUpdateNilai(context.Background(), nonAssignedDosen, krsID, domain.InputNilaiRequest{
			BlokKomponenID: mcqID, Tipe: "awal", Nilai: 80,
		}, false); !errors.Is(err, domain.ErrForbidden) {
			t.Fatalf("expected ErrForbidden on InputOrUpdateNilai by non-assigned dosen, got %v", err)
		}

		if _, err := svc.ListAuditLogs(context.Background(), nonAssignedDosen, krsID); !errors.Is(err, domain.ErrForbidden) {
			t.Fatalf("expected ErrForbidden on ListAuditLogs by non-assigned dosen, got %v", err)
		}
	})

	t.Run("rata-rata tinggi (82.50) tapi OSCE 68 (< 70) harus TIDAK_LULUS", func(t *testing.T) {
		// 88.71*0.7 + 68*0.3 = 62.097 + 20.4 = 82.50
		mcqVal := 88.71
		txRepo := &fakeNilaiTxRepo{
			krs:          &domain.KrsBlok{ID: krsID, BlokID: blokID, TahunAkademikID: taID, Version: 1},
			komponenList: komps,
			nilaiMap: map[uuid.UUID]domain.NilaiKomponen{
				mcqID: {ID: uuid.New(), KrsBlokID: krsID, BlokKomponenID: mcqID, NilaiAwal: &mcqVal, NilaiEfektif: &mcqVal, Version: 1},
			},
			konversi: defaultKonversi(),
		}
		svc := NewNilaiService(&fakeNilaiRepo{txRepo: txRepo}, nil, nil, &fakeBlokDosenRepo{assigned: true})
		actor := middleware.Actor{UserID: uuid.New(), Role: domain.RoleDosen, DosenID: &dosenID}

		got, err := svc.InputOrUpdateNilai(context.Background(), actor, krsID, domain.InputNilaiRequest{
			BlokKomponenID: osceID,
			Tipe:           "awal",
			Nilai:          68,
		}, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Status != domain.KelulusanTidakLulus {
			t.Fatalf("expected TIDAK_LULUS when OSCE=68 even though final=%.2f, got %s", *got.NilaiAkhir, got.Status)
		}
	})

	t.Run("remedial nilai 85 terpotong nilai_efektif = 70.00 dan lulus OSCE", func(t *testing.T) {
		mcqVal := 80.0
		osceAwal := 60.0
		osceNKID := uuid.New()
		txRepo := &fakeNilaiTxRepo{
			krs:          &domain.KrsBlok{ID: krsID, BlokID: blokID, TahunAkademikID: taID, Version: 1},
			komponenList: komps,
			nilaiMap: map[uuid.UUID]domain.NilaiKomponen{
				mcqID:  {ID: uuid.New(), KrsBlokID: krsID, BlokKomponenID: mcqID, NilaiAwal: &mcqVal, NilaiEfektif: &mcqVal, Version: 1},
				osceID: {ID: osceNKID, KrsBlokID: krsID, BlokKomponenID: osceID, NilaiAwal: &osceAwal, NilaiEfektif: &osceAwal, Version: 1},
			},
			konversi: defaultKonversi(),
		}
		svc := NewNilaiService(&fakeNilaiRepo{txRepo: txRepo}, nil, nil, &fakeBlokDosenRepo{assigned: true})
		actor := middleware.Actor{UserID: uuid.New(), Role: domain.RoleDosen, DosenID: &dosenID}

		ver := 1
		got, err := svc.InputOrUpdateNilai(context.Background(), actor, krsID, domain.InputNilaiRequest{
			BlokKomponenID: osceID,
			Tipe:           "remedial",
			Nilai:          85,
			Version:        &ver,
		}, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Status != domain.KelulusanLulus {
			t.Fatalf("expected LULUS after OSCE remedial capped at 70, got %s", got.Status)
		}
		// 80*0.7 + 70*0.3 = 56 + 21 = 77.00
		if got.NilaiAkhir == nil || *got.NilaiAkhir != 77.00 {
			t.Fatalf("expected nilai_akhir=77.00 (capped remedial 70), got %v", got.NilaiAkhir)
		}
		if *txRepo.nilaiMap[osceID].NilaiEfektif != 70.00 {
			t.Fatalf("expected nilai_efektif=70.00, got %.2f", *txRepo.nilaiMap[osceID].NilaiEfektif)
		}
		// Remedial kedua oleh dosen harus ditolak
		ver2 := 2
		_, err = svc.InputOrUpdateNilai(context.Background(), actor, krsID, domain.InputNilaiRequest{
			BlokKomponenID: osceID,
			Tipe:           "remedial",
			Nilai:          90,
			Version:        &ver2,
		}, false)
		if !errors.Is(err, domain.ErrBadRequest) {
			t.Fatalf("expected ErrBadRequest on second remedial, got %v", err)
		}
	})

	t.Run("nilai terkunci menolak dosen (403), menolak admin tanpa alasan (400), sukses admin override + audit log", func(t *testing.T) {
		mcqVal := 70.0
		mcqNKID := uuid.New()
		txRepo := &fakeNilaiTxRepo{
			krs:          &domain.KrsBlok{ID: krsID, BlokID: blokID, TahunAkademikID: taID, IsLocked: true, Version: 2},
			komponenList: komps,
			nilaiMap: map[uuid.UUID]domain.NilaiKomponen{
				mcqID: {ID: mcqNKID, KrsBlokID: krsID, BlokKomponenID: mcqID, NilaiAwal: &mcqVal, NilaiEfektif: &mcqVal, Version: 1},
			},
			konversi: defaultKonversi(),
		}
		svc := NewNilaiService(&fakeNilaiRepo{txRepo: txRepo}, nil, nil, &fakeBlokDosenRepo{assigned: true})

		dosenActor := middleware.Actor{UserID: uuid.New(), Role: domain.RoleDosen, DosenID: &dosenID}
		ver := 1
		if _, err := svc.InputOrUpdateNilai(context.Background(), dosenActor, krsID, domain.InputNilaiRequest{
			BlokKomponenID: mcqID, Tipe: "awal", Nilai: 85, Version: &ver,
		}, false); !errors.Is(err, domain.ErrForbidden) {
			t.Fatalf("expected ErrForbidden for locked grade by dosen, got %v", err)
		}

		adminActor := middleware.Actor{UserID: adminID, Role: domain.RoleAdminAkademik}
		if _, err := svc.InputOrUpdateNilai(context.Background(), adminActor, krsID, domain.InputNilaiRequest{
			BlokKomponenID: mcqID, Tipe: "awal", Nilai: 85, Version: &ver,
		}, true); !errors.Is(err, domain.ErrBadRequest) {
			t.Fatalf("expected ErrBadRequest when admin override lacks alasan, got %v", err)
		}

		// Tanpa menyertakan version saat update harus mengembalikan ErrConflict (409)
		if _, err := svc.InputOrUpdateNilai(context.Background(), adminActor, krsID, domain.InputNilaiRequest{
			BlokKomponenID: mcqID, Tipe: "awal", Nilai: 85, Version: nil, Alasan: "Koreksi berkas ujian",
		}, true); !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("expected ErrConflict when version is omitted on update, got %v", err)
		}

		// Konflik optimistic locking (version 99 != 1)
		staleVer := 99
		if _, err := svc.InputOrUpdateNilai(context.Background(), adminActor, krsID, domain.InputNilaiRequest{
			BlokKomponenID: mcqID, Tipe: "awal", Nilai: 85, Version: &staleVer, Alasan: "Koreksi berkas ujian",
		}, true); !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("expected ErrConflict on stale version, got %v", err)
		}

		if _, err := svc.InputOrUpdateNilai(context.Background(), adminActor, krsID, domain.InputNilaiRequest{
			BlokKomponenID: mcqID, Tipe: "awal", Nilai: 85, Version: &ver, Alasan: "Koreksi berkas ujian",
		}, true); err != nil {
			t.Fatalf("unexpected error on valid admin override: %v", err)
		}
		if len(txRepo.auditLogs) != 1 || txRepo.auditLogs[0].JenisPerubahan != domain.PerubahanAdminOverride {
			t.Fatalf("expected 1 ADMIN_OVERRIDE audit log entry, got %+v", txRepo.auditLogs)
		}
	})
}

func TestCalculateTranskrip_WeightedIPKAndRetakeReplacement(t *testing.T) {
	ta1 := uuid.New()
	ta2 := uuid.New()
	blok1 := uuid.New()
	blok2 := uuid.New()

	n45 := 45.0
	hE := "E"
	n80 := 80.0
	hA := "A"
	n75 := 75.0
	hBPlus := "B+"

	records := []domain.KrsBlokDetail{
		// Sem 1: Blok1 (4 SKS) TIDAK_LULUS (E = 0.0), Blok2 (6 SKS) LULUS (B+ = 3.5) -> IPS Sem 1 = (0*4 + 3.5*6) / 10 = 2.10
		{
			KrsBlok: domain.KrsBlok{ID: uuid.New(), BlokID: blok1, TahunAkademikID: ta1, SemesterAmbil: 1, AttemptKe: 1, NilaiAkhir: &n45, NilaiHuruf: &hE, Status: domain.KelulusanTidakLulus},
			BlokKode: "BLK-1.1", BlokNama: "Anatomi", SKS: 4, TahunAkademikKode: "2025/2026-1",
		},
		{
			KrsBlok: domain.KrsBlok{ID: uuid.New(), BlokID: blok2, TahunAkademikID: ta1, SemesterAmbil: 1, AttemptKe: 1, NilaiAkhir: &n75, NilaiHuruf: &hBPlus, Status: domain.KelulusanLulus},
			BlokKode: "BLK-1.2", BlokNama: "Biokimia", SKS: 6, TahunAkademikKode: "2025/2026-1",
		},
		// Sem 2: Mengulang Blok1 (4 SKS) -> LULUS (A = 4.0) -> IPS Sem 2 = 4.00
		// IPK harus mengambil attempt ke-2 untuk Blok1: (4.0*4 + 3.5*6) / 10 = 37 / 10 = 3.70
		{
			KrsBlok: domain.KrsBlok{ID: uuid.New(), BlokID: blok1, TahunAkademikID: ta2, SemesterAmbil: 2, AttemptKe: 2, NilaiAkhir: &n80, NilaiHuruf: &hA, Status: domain.KelulusanLulus},
			BlokKode: "BLK-1.1", BlokNama: "Anatomi", SKS: 4, TahunAkademikKode: "2025/2026-2",
		},
	}

	resp := CalculateTranskrip(domain.Mahasiswa{NIM: "A12.2024.00001", Nama: "Nadia"}, records, map[uuid.UUID][]domain.KomponenNilaiDetail{}, defaultKonversi())

	if len(resp.SemesterList) != 2 {
		t.Fatalf("expected 2 semesters, got %d", len(resp.SemesterList))
	}
	if resp.SemesterList[0].IPS != 2.10 {
		t.Fatalf("expected Sem 1 IPS=2.10, got %.2f", resp.SemesterList[0].IPS)
	}
	if resp.SemesterList[1].IPS != 4.00 {
		t.Fatalf("expected Sem 2 IPS=4.00, got %.2f", resp.SemesterList[1].IPS)
	}
	if resp.IPK != 3.70 {
		t.Fatalf("expected cumulative IPK=3.70 (latest attempt replacement), got %.2f", resp.IPK)
	}
	if resp.TotalSksLulus != 10 {
		t.Fatalf("expected TotalSksLulus=10, got %d", resp.TotalSksLulus)
	}
}
