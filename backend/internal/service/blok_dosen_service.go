package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type BlokDosenService struct {
	repo    domain.BlokDosenRepository
	blok    domain.BlokRepository
	dosen   domain.DosenRepository
	ta      domain.TahunAkademikRepository
}

func NewBlokDosenService(
	repo domain.BlokDosenRepository,
	blok domain.BlokRepository,
	dosen domain.DosenRepository,
	ta domain.TahunAkademikRepository,
) *BlokDosenService {
	return &BlokDosenService{repo: repo, blok: blok, dosen: dosen, ta: ta}
}

func (s *BlokDosenService) Assign(ctx context.Context, blokID uuid.UUID, input domain.AssignBlokDosenInput) error {
	if _, err := s.blok.GetByID(ctx, blokID); err != nil {
		return fmt.Errorf("blokDosenService.Assign blok: %w", err)
	}
	if _, err := s.dosen.GetByID(ctx, input.DosenID); err != nil {
		return fmt.Errorf("blokDosenService.Assign dosen: %w", err)
	}
	if _, err := s.ta.GetByID(ctx, input.TahunAkademikID); err != nil {
		return fmt.Errorf("blokDosenService.Assign tahun akademik: %w", err)
	}
	return s.repo.Assign(ctx, blokID, input.DosenID, input.TahunAkademikID)
}

func (s *BlokDosenService) List(ctx context.Context, dosenID *uuid.UUID, tahunAkademikID *uuid.UUID) ([]domain.BlokDosenAssignment, error) {
	return s.repo.ListByDosen(ctx, dosenID, tahunAkademikID)
}
