package service

import (
	"context"
	"fmt"
	"math"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type TranskripService struct {
	repo    domain.TranskripRepository
	mhsRepo domain.MahasiswaRepository
}

func NewTranskripService(repo domain.TranskripRepository, mhsRepo domain.MahasiswaRepository) *TranskripService {
	return &TranskripService{repo: repo, mhsRepo: mhsRepo}
}

func (s *TranskripService) GetTranskrip(ctx context.Context, mahasiswaID uuid.UUID) (*domain.TranskripResponse, error) {
	mhs, err := s.mhsRepo.GetByID(ctx, mahasiswaID)
	if err != nil {
		return nil, fmt.Errorf("transkripService.GetTranskrip mahasiswa: %w", err)
	}

	records, kompMap, konversi, err := s.repo.GetTranskripRecords(ctx, mahasiswaID)
	if err != nil {
		return nil, err
	}

	resp := CalculateTranskrip(*mhs, records, kompMap, konversi)
	return &resp, nil
}

// CalculateTranskrip computes semester IPS and cumulative IPK (latest attempt per blok_id).
func CalculateTranskrip(
	mhs domain.Mahasiswa,
	records []domain.KrsBlokDetail,
	kompMap map[uuid.UUID][]domain.KomponenNilaiDetail,
	konversi []domain.KonversiNilai,
) domain.TranskripResponse {
	bobotByHuruf := make(map[string]float64, len(konversi))
	for _, kn := range konversi {
		bobotByHuruf[kn.NilaiHuruf] = kn.BobotIPK
	}

	type semKey struct {
		taID uuid.UUID
		sem  int
	}
	semOrder := make([]semKey, 0)
	semGroups := make(map[semKey]*domain.TranskripSemester)
	semBobotSum := make(map[semKey]float64)
	semSksFinal := make(map[semKey]int)

	latestByBlok := make(map[uuid.UUID]domain.KrsBlokDetail)

	for _, rec := range records {
		key := semKey{taID: rec.TahunAkademikID, sem: rec.SemesterAmbil}
		group, exists := semGroups[key]
		if !exists {
			group = &domain.TranskripSemester{
				TahunAkademikID:   rec.TahunAkademikID,
				TahunAkademikKode: rec.TahunAkademikKode,
				SemesterAmbil:     rec.SemesterAmbil,
				BlokList:          make([]domain.TranskripBlok, 0),
			}
			semGroups[key] = group
			semOrder = append(semOrder, key)
		}

		var bobotPtr *float64
		if rec.NilaiHuruf != nil {
			if b, ok := bobotByHuruf[*rec.NilaiHuruf]; ok {
				val := b
				bobotPtr = &val
			}
		}

		komps := kompMap[rec.ID]
		if komps == nil {
			komps = make([]domain.KomponenNilaiDetail, 0)
		}

		group.BlokList = append(group.BlokList, domain.TranskripBlok{
			KrsBlokID:  rec.ID,
			BlokID:     rec.BlokID,
			Kode:       rec.BlokKode,
			Nama:       rec.BlokNama,
			SKS:        rec.SKS,
			AttemptKe:  rec.AttemptKe,
			NilaiAkhir: rec.NilaiAkhir,
			NilaiHuruf: rec.NilaiHuruf,
			BobotIPK:   bobotPtr,
			Status:     rec.Status,
			IsLocked:   rec.IsLocked,
			Komponen:   komps,
		})
		group.TotalSks += rec.SKS

		if (rec.Status == domain.KelulusanLulus || rec.Status == domain.KelulusanTidakLulus) && bobotPtr != nil {
			semBobotSum[key] += (*bobotPtr) * float64(rec.SKS)
			semSksFinal[key] += rec.SKS
		}

		// Track latest attempt per blok_id for IPK
		if prev, has := latestByBlok[rec.BlokID]; !has || rec.AttemptKe > prev.AttemptKe {
			latestByBlok[rec.BlokID] = rec
		}
	}

	semesterList := make([]domain.TranskripSemester, 0, len(semOrder))
	for _, key := range semOrder {
		group := semGroups[key]
		if sks := semSksFinal[key]; sks > 0 {
			group.IPS = math.Round((semBobotSum[key]/float64(sks))*100) / 100
		}
		semesterList = append(semesterList, *group)
	}

	totalBobotKumulatif := 0.0
	totalSksKumulatif := 0
	totalSksLulus := 0

	for _, rec := range latestByBlok {
		if rec.Status != domain.KelulusanLulus && rec.Status != domain.KelulusanTidakLulus {
			continue
		}
		if rec.Status == domain.KelulusanLulus {
			totalSksLulus += rec.SKS
		}
		if rec.NilaiHuruf != nil {
			if bobot, ok := bobotByHuruf[*rec.NilaiHuruf]; ok {
				totalBobotKumulatif += bobot * float64(rec.SKS)
				totalSksKumulatif += rec.SKS
			}
		}
	}

	ipk := 0.0
	if totalSksKumulatif > 0 {
		ipk = math.Round((totalBobotKumulatif/float64(totalSksKumulatif))*100) / 100
	}

	return domain.TranskripResponse{
		Mahasiswa:         mhs,
		IPK:               ipk,
		TotalSksLulus:     totalSksLulus,
		TotalSksKumulatif: totalSksKumulatif,
		SemesterList:      semesterList,
	}
}
