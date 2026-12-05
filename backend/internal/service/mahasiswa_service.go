package service

import (
	"context"
	"fmt"
	"net/mail"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

var nimRegex = regexp.MustCompile(`^[A-Z][0-9]{2}\.[0-9]{4}\.[0-9]{5}$`)

type MahasiswaService struct {
	repo domain.MahasiswaRepository
}

func NewMahasiswaService(repo domain.MahasiswaRepository) *MahasiswaService {
	return &MahasiswaService{repo: repo}
}

func (s *MahasiswaService) List(ctx context.Context, filter domain.MahasiswaFilter) (domain.PaginatedResult[domain.Mahasiswa], error) {
	if filter.Status != "" && !isValidStatusMahasiswa(domain.StatusMahasiswa(filter.Status)) {
		return domain.PaginatedResult[domain.Mahasiswa]{}, fmt.Errorf("filter status tidak valid: %w", domain.ErrBadRequest)
	}
	return s.repo.List(ctx, filter)
}

func (s *MahasiswaService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Mahasiswa, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *MahasiswaService) Create(ctx context.Context, input domain.CreateMahasiswaInput) (*domain.Mahasiswa, error) {
	cleaned, err := validateMahasiswaInput(input.NIM, input.Nama, input.Email, input.Angkatan, input.Status)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, cleaned)
}

func (s *MahasiswaService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateMahasiswaInput) (*domain.Mahasiswa, error) {
	cleaned, err := validateMahasiswaInput(input.NIM, input.Nama, input.Email, input.Angkatan, input.Status)
	if err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, domain.UpdateMahasiswaInput(cleaned))
}

func (s *MahasiswaService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func validateMahasiswaInput(nim, nama, email string, angkatan int, status domain.StatusMahasiswa) (domain.CreateMahasiswaInput, error) {
	nim = strings.TrimSpace(nim)
	nama = strings.TrimSpace(nama)
	email = strings.TrimSpace(strings.ToLower(email))

	if !nimRegex.MatchString(nim) {
		return domain.CreateMahasiswaInput{}, fmt.Errorf("format NIM wajib sesuai pola ^[A-Z][0-9]{2}\\.[0-9]{4}\\.[0-9]{5}$ (contoh: A12.2024.00001): %w", domain.ErrBadRequest)
	}
	if nama == "" || len(nama) > 150 {
		return domain.CreateMahasiswaInput{}, fmt.Errorf("nama wajib diisi (maksimal 150 karakter): %w", domain.ErrBadRequest)
	}
	if email == "" || len(email) > 150 {
		return domain.CreateMahasiswaInput{}, fmt.Errorf("email wajib diisi (maksimal 150 karakter): %w", domain.ErrBadRequest)
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return domain.CreateMahasiswaInput{}, fmt.Errorf("format email tidak valid: %w", domain.ErrBadRequest)
	}
	if angkatan < 1990 || angkatan > 2100 {
		return domain.CreateMahasiswaInput{}, fmt.Errorf("angkatan harus antara 1990 dan 2100: %w", domain.ErrBadRequest)
	}
	if status == "" {
		status = domain.StatusAktif
	}
	if !isValidStatusMahasiswa(status) {
		return domain.CreateMahasiswaInput{}, fmt.Errorf("status mahasiswa harus aktif, cuti, lulus, atau dropout: %w", domain.ErrBadRequest)
	}

	return domain.CreateMahasiswaInput{
		NIM:      nim,
		Nama:     nama,
		Email:    email,
		Angkatan: angkatan,
		Status:   status,
	}, nil
}

func isValidStatusMahasiswa(status domain.StatusMahasiswa) bool {
	switch status {
	case domain.StatusAktif, domain.StatusCuti, domain.StatusLulus, domain.StatusDropout:
		return true
	default:
		return false
	}
}
