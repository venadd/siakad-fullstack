package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

const MaxSksPerSemester = 24

type KrsService struct {
	krsRepo domain.KrsRepository
	mhsRepo domain.MahasiswaRepository
	taRepo  domain.TahunAkademikRepository
	blkRepo domain.BlokRepository
}

func NewKrsService(
	krsRepo domain.KrsRepository,
	mhsRepo domain.MahasiswaRepository,
	taRepo domain.TahunAkademikRepository,
	blkRepo domain.BlokRepository,
) *KrsService {
	return &KrsService{
		krsRepo: krsRepo,
		mhsRepo: mhsRepo,
		taRepo:  taRepo,
		blkRepo: blkRepo,
	}
}

func (s *KrsService) Register(ctx context.Context, input domain.RegisterKrsInput) (*domain.KrsBlok, error) {
	if input.MahasiswaID == uuid.Nil || input.BlokID == uuid.Nil || input.TahunAkademikID == uuid.Nil {
		return nil, fmt.Errorf("mahasiswa_id, blok_id, dan tahun_akademik_id wajib diisi: %w", domain.ErrBadRequest)
	}
	if input.SemesterAmbil < 1 || input.SemesterAmbil > 14 {
		return nil, fmt.Errorf("semester_ambil harus antara 1 dan 14: %w", domain.ErrBadRequest)
	}

	var created *domain.KrsBlok
	err := s.krsRepo.RunInTx(ctx, func(txRepo domain.KrsTxRepository) error {
		// 1. Lock & validate student status ('aktif' only)
		mhs, err := txRepo.GetMahasiswaForUpdate(ctx, input.MahasiswaID)
		if err != nil {
			return err
		}
		if mhs.Status != domain.StatusAktif {
			return fmt.Errorf("mahasiswa berstatus %q tidak diperbolehkan melakukan registrasi KRS: %w", mhs.Status, domain.ErrBadRequest)
		}

		// 2. Verify block & academic year exist
		blok, err := txRepo.GetBlokByID(ctx, input.BlokID)
		if err != nil {
			return err
		}
		if _, err := txRepo.GetTahunAkademikByID(ctx, input.TahunAkademikID); err != nil {
			return err
		}

		// 3. Validate all prerequisites have status 'LULUS'
		missingPrereqs, err := txRepo.GetPrasyaratStatusForMahasiswa(ctx, input.MahasiswaID, input.BlokID)
		if err != nil {
			return err
		}
		if len(missingPrereqs) > 0 {
			return fmt.Errorf("prasyarat blok belum lulus (%s): %w", strings.Join(missingPrereqs, ", "), domain.ErrBadRequest)
		}

		// 4. Validate retake rules: only allowed if last attempt was TIDAK_LULUS
		attempts, err := txRepo.GetBlokAttempts(ctx, input.MahasiswaID, input.BlokID)
		if err != nil {
			return err
		}
		attemptKe := 1
		if len(attempts) > 0 {
			for _, att := range attempts {
				if att.Status == domain.KelulusanLulus {
					return fmt.Errorf("blok %s sudah lulus dan tidak dapat diambil ulang: %w", blok.Kode, domain.ErrBadRequest)
				}
				if att.Status == domain.KelulusanBelumDinilai {
					return fmt.Errorf("blok %s sedang diambil dan belum dinilai: %w", blok.Kode, domain.ErrBadRequest)
				}
			}
			last := attempts[len(attempts)-1]
			if last.Status != domain.KelulusanTidakLulus {
				return fmt.Errorf("pengambilan ulang blok %s hanya diizinkan jika percobaan sebelumnya TIDAK_LULUS: %w", blok.Kode, domain.ErrBadRequest)
			}
			attemptKe = last.AttemptKe + 1
		}

		// 5. Enforce 24 SKS limit per semester_ambil & tahun_akademik_id
		currentSKS, err := txRepo.GetTotalSKSInSemester(ctx, input.MahasiswaID, input.TahunAkademikID, input.SemesterAmbil)
		if err != nil {
			return err
		}
		if currentSKS+blok.SKS > MaxSksPerSemester {
			return fmt.Errorf("total SKS semester (%d + %d = %d) melebihi batas maksimal %d SKS: %w",
				currentSKS, blok.SKS, currentSKS+blok.SKS, MaxSksPerSemester, domain.ErrBadRequest)
		}

		created, err = txRepo.InsertKrsBlok(ctx, domain.KrsBlok{
			MahasiswaID:     input.MahasiswaID,
			BlokID:          input.BlokID,
			TahunAkademikID: input.TahunAkademikID,
			SemesterAmbil:   input.SemesterAmbil,
			AttemptKe:       attemptKe,
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *KrsService) ListByMahasiswa(ctx context.Context, mahasiswaID uuid.UUID, tahunAkademikID *uuid.UUID, semesterAmbil *int) ([]domain.KrsBlokDetail, error) {
	return s.krsRepo.ListByMahasiswa(ctx, mahasiswaID, tahunAkademikID, semesterAmbil)
}

func (s *KrsService) GetOverview(ctx context.Context, mahasiswaID uuid.UUID, tahunAkademikID *uuid.UUID, semesterAmbil *int) (*domain.KrsOverview, error) {
	mhs, err := s.mhsRepo.GetByID(ctx, mahasiswaID)
	if err != nil {
		return nil, err
	}

	var targetTA *domain.TahunAkademik
	if tahunAkademikID != nil {
		targetTA, err = s.taRepo.GetByID(ctx, *tahunAkademikID)
		if err != nil {
			return nil, err
		}
	} else {
		isAktif := true
		taPage, err := s.taRepo.List(ctx, domain.TahunAkademikFilter{Page: 1, Limit: 1, IsAktif: &isAktif})
		if err != nil {
			return nil, err
		}
		if len(taPage.Items) == 0 {
			return nil, fmt.Errorf("tidak ada tahun akademik aktif: %w", domain.ErrNotFound)
		}
		targetTA = &taPage.Items[0]
	}

	daftarKrs, err := s.krsRepo.ListByMahasiswa(ctx, mahasiswaID, &targetTA.ID, semesterAmbil)
	if err != nil {
		return nil, err
	}

	totalSKS := 0
	for _, k := range daftarKrs {
		totalSKS += k.SKS
	}

	passedMap, err := s.krsRepo.GetPassedBlokIDs(ctx, mahasiswaID)
	if err != nil {
		return nil, err
	}
	latestAttemptMap, err := s.krsRepo.GetLatestAttemptMap(ctx, mahasiswaID)
	if err != nil {
		return nil, err
	}

	allBloks, err := s.blkRepo.List(ctx, domain.BlokFilter{Page: 1, Limit: 100})
	if err != nil {
		return nil, err
	}

	available := make([]domain.AvailableBlokForKrs, 0, len(allBloks.Items))
	for _, b := range allBloks.Items {
		missing := make([]string, 0)
		for _, p := range b.Prasyarat {
			if !passedMap[p.ID] {
				missing = append(missing, p.Kode)
			}
		}

		latest, hasAttempt := latestAttemptMap[b.ID]
		sudahLulus := hasAttempt && latest.Status == domain.KelulusanLulus
		sedangDiambil := hasAttempt && latest.Status == domain.KelulusanBelumDinilai
		bisaUlang := hasAttempt && latest.Status == domain.KelulusanTidakLulus
		nextAttempt := 1
		if hasAttempt {
			nextAttempt = latest.AttemptKe + 1
		}

		var reasons []string
		if mhs.Status != domain.StatusAktif {
			reasons = append(reasons, fmt.Sprintf("Status mahasiswa %s", mhs.Status))
		}
		if len(missing) > 0 {
			reasons = append(reasons, fmt.Sprintf("Prasyarat belum lulus: %s", strings.Join(missing, ", ")))
		}
		if sudahLulus {
			reasons = append(reasons, "Sudah lulus")
		} else if sedangDiambil {
			reasons = append(reasons, "Sedang diambil (belum dinilai)")
		}
		if totalSKS+b.SKS > MaxSksPerSemester {
			reasons = append(reasons, fmt.Sprintf("Melebihi batas %d SKS", MaxSksPerSemester))
		}

		available = append(available, domain.AvailableBlokForKrs{
			Blok:               b,
			PrasyaratTerpenuhi: len(missing) == 0,
			PrasyaratKurang:    missing,
			SudahLulus:         sudahLulus,
			SedangDiambil:      sedangDiambil,
			BisaAmbilUlang:     bisaUlang,
			AttemptBerikutnya:  nextAttempt,
			BisaRegistrasi:     len(reasons) == 0,
			AlasanBlokir:       strings.Join(reasons, "; "),
		})
	}

	sisaSKS := MaxSksPerSemester - totalSKS
	if sisaSKS < 0 {
		sisaSKS = 0
	}

	return &domain.KrsOverview{
		Mahasiswa:       *mhs,
		TahunAkademik:   *targetTA,
		TotalSksDiambil: totalSKS,
		MaxSks:          MaxSksPerSemester,
		SisaSks:         sisaSKS,
		DaftarKrs:       daftarKrs,
		BlokTersedia:    available,
	}, nil
}
