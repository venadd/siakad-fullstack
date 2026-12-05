package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type TahunAkademikService struct {
	repo domain.TahunAkademikRepository
}

func NewTahunAkademikService(repo domain.TahunAkademikRepository) *TahunAkademikService {
	return &TahunAkademikService{repo: repo}
}

func (s *TahunAkademikService) List(ctx context.Context, filter domain.TahunAkademikFilter) (domain.PaginatedResult[domain.TahunAkademik], error) {
	return s.repo.List(ctx, filter)
}

func (s *TahunAkademikService) GetByID(ctx context.Context, id uuid.UUID) (*domain.TahunAkademik, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *TahunAkademikService) Create(ctx context.Context, input domain.UpsertTahunAkademikInput) (*domain.TahunAkademik, error) {
	ta, err := validateTahunAkademikInput(input)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, ta)
}

func (s *TahunAkademikService) Update(ctx context.Context, id uuid.UUID, input domain.UpsertTahunAkademikInput) (*domain.TahunAkademik, error) {
	ta, err := validateTahunAkademikInput(input)
	if err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, ta)
}

func (s *TahunAkademikService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func validateTahunAkademikInput(input domain.UpsertTahunAkademikInput) (domain.TahunAkademik, error) {
	kode := strings.TrimSpace(input.Kode)
	if kode == "" || len(kode) > 15 {
		return domain.TahunAkademik{}, fmt.Errorf("kode tahun akademik wajib diisi (maksimal 15 karakter): %w", domain.ErrBadRequest)
	}
	if input.TahunMulai < 1990 || input.TahunSelesai < input.TahunMulai {
		return domain.TahunAkademik{}, fmt.Errorf("tahun_selesai wajib >= tahun_mulai: %w", domain.ErrBadRequest)
	}
	if input.Semester != 1 && input.Semester != 2 {
		return domain.TahunAkademik{}, fmt.Errorf("semester tahun akademik wajib 1 atau 2: %w", domain.ErrBadRequest)
	}

	tglMulai, err := time.Parse("2006-01-02", strings.TrimSpace(input.TanggalMulai))
	if err != nil {
		return domain.TahunAkademik{}, fmt.Errorf("tanggal_mulai harus berformat YYYY-MM-DD: %w", domain.ErrBadRequest)
	}
	tglSelesai, err := time.Parse("2006-01-02", strings.TrimSpace(input.TanggalSelesai))
	if err != nil {
		return domain.TahunAkademik{}, fmt.Errorf("tanggal_selesai harus berformat YYYY-MM-DD: %w", domain.ErrBadRequest)
	}
	if tglSelesai.Before(tglMulai) {
		return domain.TahunAkademik{}, fmt.Errorf("tanggal_selesai tidak boleh sebelum tanggal_mulai: %w", domain.ErrBadRequest)
	}

	return domain.TahunAkademik{
		Kode:           kode,
		TahunMulai:     input.TahunMulai,
		TahunSelesai:   input.TahunSelesai,
		Semester:       input.Semester,
		TanggalMulai:   tglMulai,
		TanggalSelesai: tglSelesai,
		IsAktif:        input.IsAktif,
	}, nil
}
