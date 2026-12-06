package service

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/middleware"
)

const (
	MaxRemedialEffectiveScore = 70.00
	MinBlockPassingScore      = 60.00
)

type NilaiService struct {
	repo          domain.NilaiRepository
	blokRepo      domain.BlokRepository
	taRepo        domain.TahunAkademikRepository
	blokDosenRepo domain.BlokDosenRepository
}

func NewNilaiService(
	repo domain.NilaiRepository,
	blokRepo domain.BlokRepository,
	taRepo domain.TahunAkademikRepository,
	blokDosenRepo domain.BlokDosenRepository,
) *NilaiService {
	return &NilaiService{
		repo:          repo,
		blokRepo:      blokRepo,
		taRepo:        taRepo,
		blokDosenRepo: blokDosenRepo,
	}
}

func (s *NilaiService) GetPeserta(ctx context.Context, actor middleware.Actor, blokID, tahunAkademikID uuid.UUID) (*domain.PesertaBlokResponse, error) {
	blok, err := s.blokRepo.GetByID(ctx, blokID)
	if err != nil {
		return nil, err
	}
	ta, err := s.taRepo.GetByID(ctx, tahunAkademikID)
	if err != nil {
		return nil, err
	}

	if actor.Role == domain.RoleDosen {
		if actor.DosenID == nil {
			return nil, fmt.Errorf("akun dosen belum tertaut ke profil dosen: %w", domain.ErrForbidden)
		}
		assigned, err := s.blokDosenRepo.IsDosenAssigned(ctx, *actor.DosenID, blokID, tahunAkademikID)
		if err != nil {
			return nil, fmt.Errorf("nilaiService.GetPeserta check assignment: %w", err)
		}
		if !assigned {
			return nil, fmt.Errorf("dosen tidak ditugaskan pada blok dan tahun akademik ini: %w", domain.ErrForbidden)
		}
	}

	peserta, err := s.repo.GetPesertaByBlokAndTA(ctx, blokID, tahunAkademikID)
	if err != nil {
		return nil, err
	}

	return &domain.PesertaBlokResponse{
		Blok:          *blok,
		TahunAkademik: *ta,
		Peserta:       peserta,
	}, nil
}

func (s *NilaiService) InputOrUpdateNilai(
	ctx context.Context,
	actor middleware.Actor,
	krsBlokID uuid.UUID,
	input domain.InputNilaiRequest,
	isOverride bool,
) (*domain.KrsBlok, error) {
	if input.BlokKomponenID == uuid.Nil {
		return nil, fmt.Errorf("blok_komponen_id wajib diisi: %w", domain.ErrBadRequest)
	}
	if math.IsNaN(input.Nilai) || input.Nilai < 0 || input.Nilai > 100 {
		return nil, fmt.Errorf("nilai harus berada pada rentang 0–100: %w", domain.ErrBadRequest)
	}
	tipe := strings.TrimSpace(strings.ToLower(input.Tipe))
	if tipe == "" {
		tipe = "awal"
	}
	if tipe != "awal" && tipe != "remedial" {
		return nil, fmt.Errorf("tipe nilai harus 'awal' atau 'remedial': %w", domain.ErrBadRequest)
	}

	nilaiRounded := math.Round(input.Nilai*100) / 100
	alasan := strings.TrimSpace(input.Alasan)

	var updatedKrs *domain.KrsBlok
	err := s.repo.RunInTx(ctx, func(txRepo domain.NilaiTxRepository) error {
		krs, err := txRepo.GetKrsBlokForUpdate(ctx, krsBlokID)
		if err != nil {
			return err
		}

		// RBAC & Ownership checks
		if actor.Role == domain.RoleDosen {
			if isOverride {
				return fmt.Errorf("hanya admin_akademik yang dapat melakukan override nilai: %w", domain.ErrForbidden)
			}
			if actor.DosenID == nil {
				return fmt.Errorf("akun dosen belum tertaut ke profil dosen: %w", domain.ErrForbidden)
			}
			assigned, err := s.blokDosenRepo.IsDosenAssigned(ctx, *actor.DosenID, krs.BlokID, krs.TahunAkademikID)
			if err != nil {
				return fmt.Errorf("nilaiService check blok_dosen: %w", err)
			}
			if !assigned {
				return fmt.Errorf("dosen tidak memiliki hak akses menilai blok ini: %w", domain.ErrForbidden)
			}
			if krs.IsLocked {
				return fmt.Errorf("nilai blok sudah dikunci; hubungi admin_akademik untuk override: %w", domain.ErrForbidden)
			}
		}

		if krs.IsLocked {
			if actor.Role != domain.RoleAdminAkademik {
				return fmt.Errorf("nilai blok sudah dikunci: %w", domain.ErrForbidden)
			}
			if alasan == "" {
				return fmt.Errorf("alasan wajib diisi saat melakukan override nilai yang terkunci: %w", domain.ErrBadRequest)
			}
		}

		komponenList, err := txRepo.GetBlokKomponenList(ctx, krs.BlokID)
		if err != nil {
			return err
		}
		var targetKomp *domain.BlokKomponen
		for i := range komponenList {
			if komponenList[i].ID == input.BlokKomponenID {
				targetKomp = &komponenList[i]
				break
			}
		}
		if targetKomp == nil {
			return fmt.Errorf("blok_komponen_id tidak termasuk dalam blok KRS ini: %w", domain.ErrBadRequest)
		}

		existingMap, err := txRepo.GetNilaiKomponenMap(ctx, krsBlokID)
		if err != nil {
			return err
		}
		existing, hasExisting := existingMap[input.BlokKomponenID]

		var savedNK *domain.NilaiKomponen
		var jenisPerubahan domain.JenisPerubahanNilai
		var nilaiLama *float64
		overrideActive := krs.IsLocked || (isOverride && actor.Role == domain.RoleAdminAkademik)

		if tipe == "awal" {
			if !hasExisting {
				if input.Version != nil && *input.Version != 0 {
					return fmt.Errorf("konflik versi optimistic locking pada komponen baru: %w", domain.ErrConflict)
				}
				eff := nilaiRounded
				savedNK, err = txRepo.InsertNilaiKomponen(ctx, domain.NilaiKomponen{
					KrsBlokID:      krsBlokID,
					BlokKomponenID: input.BlokKomponenID,
					NilaiAwal:      &nilaiRounded,
					NilaiEfektif:   &eff,
				})
				if err != nil {
					return err
				}
				jenisPerubahan = domain.PerubahanInputNilai
				if overrideActive {
					jenisPerubahan = domain.PerubahanAdminOverride
				}
			} else {
				if input.Version == nil {
					return fmt.Errorf("version wajib disertakan untuk pembaruan nilai komponen: %w", domain.ErrConflict)
				}
				expectedVer := *input.Version
				nilaiLama = existing.NilaiAwal
				eff := nilaiRounded
				if existing.NilaiRemedial != nil {
					eff = math.Min(*existing.NilaiRemedial, MaxRemedialEffectiveScore)
				}
				savedNK, err = txRepo.UpdateNilaiKomponenWithVersion(ctx, domain.NilaiKomponen{
					ID:             existing.ID,
					KrsBlokID:      krsBlokID,
					BlokKomponenID: input.BlokKomponenID,
					NilaiAwal:      &nilaiRounded,
					NilaiRemedial:  existing.NilaiRemedial,
					NilaiEfektif:   &eff,
				}, expectedVer)
				if err != nil {
					return err
				}
				jenisPerubahan = domain.PerubahanUpdateNilai
				if overrideActive {
					jenisPerubahan = domain.PerubahanAdminOverride
				}
			}
		} else { // tipe == "remedial"
			if !hasExisting || existing.NilaiAwal == nil {
				return fmt.Errorf("nilai awal komponen wajib diinput sebelum remedial: %w", domain.ErrBadRequest)
			}
			if *existing.NilaiAwal >= targetKomp.NilaiMinimalLulus {
				return fmt.Errorf("remedial hanya diizinkan jika nilai awal (%.2f) di bawah nilai minimal lulus (%.2f): %w",
					*existing.NilaiAwal, targetKomp.NilaiMinimalLulus, domain.ErrBadRequest)
			}
			if existing.NilaiRemedial != nil && !overrideActive {
				return fmt.Errorf("remedial maksimal hanya 1 kali per komponen: %w", domain.ErrBadRequest)
			}
			if input.Version == nil {
				return fmt.Errorf("version wajib disertakan untuk input remedial: %w", domain.ErrConflict)
			}

			expectedVer := *input.Version
			nilaiLama = existing.NilaiRemedial
			if nilaiLama == nil {
				nilaiLama = existing.NilaiAwal
			}

			eff := math.Min(nilaiRounded, MaxRemedialEffectiveScore)
			savedNK, err = txRepo.UpdateNilaiKomponenWithVersion(ctx, domain.NilaiKomponen{
				ID:             existing.ID,
				KrsBlokID:      krsBlokID,
				BlokKomponenID: input.BlokKomponenID,
				NilaiAwal:      existing.NilaiAwal,
				NilaiRemedial:  &nilaiRounded,
				NilaiEfektif:   &eff,
			}, expectedVer)
			if err != nil {
				return err
			}

			jenisPerubahan = domain.PerubahanInputRemedial
			if overrideActive {
				jenisPerubahan = domain.PerubahanAdminOverride
			}
		}

		var alasanPtr *string
		if alasan != "" {
			alasanPtr = &alasan
		}
		if err := txRepo.InsertAuditLog(ctx, domain.AuditLogNilai{
			NilaiKomponenID: savedNK.ID,
			DiubahOleh:      actor.UserID,
			JenisPerubahan:  jenisPerubahan,
			NilaiLama:       nilaiLama,
			NilaiBaru:       nilaiRounded,
			Alasan:          alasanPtr,
		}); err != nil {
			return err
		}

		existingMap[input.BlokKomponenID] = *savedNK
		konversi, err := txRepo.ListKonversiNilai(ctx)
		if err != nil {
			return err
		}

		nilaiAkhirPtr, nilaiHurufPtr, status := evaluateBlockResult(komponenList, existingMap, konversi)
		updatedKrs, err = txRepo.UpdateKrsBlokGrading(ctx, krsBlokID, nilaiAkhirPtr, nilaiHurufPtr, status)
		return err
	})
	if err != nil {
		return nil, err
	}
	return updatedKrs, nil
}

func (s *NilaiService) LockNilai(ctx context.Context, krsBlokID uuid.UUID, version int) (*domain.KrsBlok, error) {
	if version < 1 {
		return nil, fmt.Errorf("version wajib >= 1 untuk mengunci nilai: %w", domain.ErrBadRequest)
	}
	var locked *domain.KrsBlok
	err := s.repo.RunInTx(ctx, func(txRepo domain.NilaiTxRepository) error {
		krs, err := txRepo.GetKrsBlokForUpdate(ctx, krsBlokID)
		if err != nil {
			return err
		}
		if krs.Version != version {
			return fmt.Errorf("konflik optimistic locking saat mengunci nilai blok: %w", domain.ErrConflict)
		}
		if krs.IsLocked {
			locked = krs
			return nil
		}
		locked, err = txRepo.LockKrsBlok(ctx, krsBlokID, version)
		return err
	})
	if err != nil {
		return nil, err
	}
	return locked, nil
}

func (s *NilaiService) ListAuditLogs(ctx context.Context, actor middleware.Actor, krsBlokID uuid.UUID) ([]domain.AuditLogDetail, error) {
	krs, err := s.repo.GetKrsBlokBasic(ctx, krsBlokID)
	if err != nil {
		return nil, err
	}
	if actor.Role == domain.RoleDosen {
		if actor.DosenID == nil {
			return nil, fmt.Errorf("akun dosen belum tertaut ke profil dosen: %w", domain.ErrForbidden)
		}
		assigned, err := s.blokDosenRepo.IsDosenAssigned(ctx, *actor.DosenID, krs.BlokID, krs.TahunAkademikID)
		if err != nil {
			return nil, fmt.Errorf("nilaiService.ListAuditLogs check assignment: %w", err)
		}
		if !assigned {
			return nil, fmt.Errorf("dosen tidak memiliki akses audit log blok ini: %w", domain.ErrForbidden)
		}
	}
	return s.repo.ListAuditLogsByKrsBlok(ctx, krsBlokID)
}

func evaluateBlockResult(
	komponenList []domain.BlokKomponen,
	nilaiMap map[uuid.UUID]domain.NilaiKomponen,
	konversi []domain.KonversiNilai,
) (*float64, *string, domain.StatusKelulusan) {
	allWajibGraded := true
	allWajibPassed := true
	weightedSum := 0.0

	for _, komp := range komponenList {
		nk, exists := nilaiMap[komp.ID]
		if !exists || nk.NilaiEfektif == nil {
			if komp.IsWajib {
				allWajibGraded = false
			}
			continue
		}

		eff := *nk.NilaiEfektif
		weightedSum += eff * (komp.Bobot / 100.0)
		if komp.IsWajib && eff < komp.NilaiMinimalLulus {
			allWajibPassed = false
		}
	}

	if !allWajibGraded {
		return nil, nil, domain.KelulusanBelumDinilai
	}

	nilaiAkhir := math.Round(weightedSum*100) / 100
	huruf := resolveNilaiHuruf(nilaiAkhir, konversi)

	status := domain.KelulusanTidakLulus
	if nilaiAkhir >= MinBlockPassingScore && allWajibPassed {
		status = domain.KelulusanLulus
	}

	return &nilaiAkhir, &huruf, status
}

func resolveNilaiHuruf(nilaiAkhir float64, konversi []domain.KonversiNilai) string {
	for _, kn := range konversi {
		if nilaiAkhir >= kn.NilaiMinimum {
			return kn.NilaiHuruf
		}
	}
	return "E"
}
