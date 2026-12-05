package service

import (
	"context"
	"fmt"
	"net/mail"
	"strings"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type DosenService struct {
	repo domain.DosenRepository
}

func NewDosenService(repo domain.DosenRepository) *DosenService {
	return &DosenService{repo: repo}
}

func (s *DosenService) List(ctx context.Context, filter domain.DosenFilter) (domain.PaginatedResult[domain.Dosen], error) {
	return s.repo.List(ctx, filter)
}

func (s *DosenService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Dosen, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *DosenService) Create(ctx context.Context, input domain.UpsertDosenInput) (*domain.Dosen, error) {
	cleaned, err := validateDosenInput(input)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, cleaned)
}

func (s *DosenService) Update(ctx context.Context, id uuid.UUID, input domain.UpsertDosenInput) (*domain.Dosen, error) {
	cleaned, err := validateDosenInput(input)
	if err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, cleaned)
}

func (s *DosenService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func validateDosenInput(input domain.UpsertDosenInput) (domain.UpsertDosenInput, error) {
	nip := strings.TrimSpace(input.NIP)
	nama := strings.TrimSpace(input.Nama)
	email := strings.TrimSpace(strings.ToLower(input.Email))

	if nip == "" || len(nip) > 30 {
		return domain.UpsertDosenInput{}, fmt.Errorf("NIP wajib diisi (maksimal 30 karakter): %w", domain.ErrBadRequest)
	}
	if nama == "" || len(nama) > 150 {
		return domain.UpsertDosenInput{}, fmt.Errorf("nama dosen wajib diisi (maksimal 150 karakter): %w", domain.ErrBadRequest)
	}
	if email == "" || len(email) > 150 {
		return domain.UpsertDosenInput{}, fmt.Errorf("email dosen wajib diisi (maksimal 150 karakter): %w", domain.ErrBadRequest)
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return domain.UpsertDosenInput{}, fmt.Errorf("format email dosen tidak valid: %w", domain.ErrBadRequest)
	}

	return domain.UpsertDosenInput{
		NIP:   nip,
		Nama:  nama,
		Email: email,
	}, nil
}
