package service

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type BlokService struct {
	repo domain.BlokRepository
}

func NewBlokService(repo domain.BlokRepository) *BlokService {
	return &BlokService{repo: repo}
}

func (s *BlokService) List(ctx context.Context, filter domain.BlokFilter) (domain.PaginatedResult[domain.Blok], error) {
	if filter.Semester != nil && (*filter.Semester < 1 || *filter.Semester > 8) {
		return domain.PaginatedResult[domain.Blok]{}, fmt.Errorf("filter semester harus antara 1 dan 8: %w", domain.ErrBadRequest)
	}
	return s.repo.List(ctx, filter)
}

func (s *BlokService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Blok, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *BlokService) Create(ctx context.Context, input domain.UpsertBlokInput) (*domain.Blok, error) {
	blok, komponen, prereqs, err := validateBlokPayload(nil, input)
	if err != nil {
		return nil, err
	}
	if len(prereqs) > 0 {
		ok, err := s.repo.ExistsAll(ctx, prereqs)
		if err != nil {
			return nil, fmt.Errorf("blokService.Create verify prerequisites: %w", err)
		}
		if !ok {
			return nil, fmt.Errorf("satu atau lebih blok prasyarat tidak ditemukan: %w", domain.ErrBadRequest)
		}
	}
	return s.repo.CreateWithDetails(ctx, blok, komponen, prereqs)
}

func (s *BlokService) Update(ctx context.Context, id uuid.UUID, input domain.UpsertBlokInput) (*domain.Blok, error) {
	blok, komponen, prereqs, err := validateBlokPayload(&id, input)
	if err != nil {
		return nil, err
	}
	if len(prereqs) > 0 {
		ok, err := s.repo.ExistsAll(ctx, prereqs)
		if err != nil {
			return nil, fmt.Errorf("blokService.Update verify prerequisites: %w", err)
		}
		if !ok {
			return nil, fmt.Errorf("satu atau lebih blok prasyarat tidak ditemukan: %w", domain.ErrBadRequest)
		}

		graph, err := s.repo.GetPrerequisiteGraph(ctx)
		if err != nil {
			return nil, fmt.Errorf("blokService.Update load graph: %w", err)
		}
		graph[id] = prereqs
		if hasCycle(id, graph) {
			return nil, fmt.Errorf("siklus prasyarat blok terdeteksi: %w", domain.ErrBadRequest)
		}
	}
	return s.repo.UpdateWithDetails(ctx, id, blok, komponen, prereqs)
}

func (s *BlokService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func validateBlokPayload(selfID *uuid.UUID, input domain.UpsertBlokInput) (domain.Blok, []domain.BlokKomponen, []uuid.UUID, error) {
	kode := strings.TrimSpace(input.Kode)
	nama := strings.TrimSpace(input.Nama)

	if kode == "" || len(kode) > 20 {
		return domain.Blok{}, nil, nil, fmt.Errorf("kode blok wajib diisi (maksimal 20 karakter): %w", domain.ErrBadRequest)
	}
	if nama == "" || len(nama) > 150 {
		return domain.Blok{}, nil, nil, fmt.Errorf("nama blok wajib diisi (maksimal 150 karakter): %w", domain.ErrBadRequest)
	}
	if input.SKS <= 0 {
		return domain.Blok{}, nil, nil, fmt.Errorf("SKS blok wajib lebih dari 0: %w", domain.ErrBadRequest)
	}
	if input.Semester < 1 || input.Semester > 8 {
		return domain.Blok{}, nil, nil, fmt.Errorf("semester kurikulum harus antara 1 dan 8: %w", domain.ErrBadRequest)
	}
	if len(input.Komponen) == 0 {
		return domain.Blok{}, nil, nil, fmt.Errorf("blok wajib memiliki minimal 1 komponen penilaian: %w", domain.ErrBadRequest)
	}

	seenKomponen := make(map[domain.JenisKomponen]struct{}, len(input.Komponen))
	komponenList := make([]domain.BlokKomponen, 0, len(input.Komponen))
	totalBobot := 0.0

	for _, k := range input.Komponen {
		if !isValidJenisKomponen(k.NamaKomponen) {
			return domain.Blok{}, nil, nil, fmt.Errorf("jenis komponen %q tidak valid (harus MCQ, PBL, Skills_Lab, atau OSCE): %w", k.NamaKomponen, domain.ErrBadRequest)
		}
		if _, dup := seenKomponen[k.NamaKomponen]; dup {
			return domain.Blok{}, nil, nil, fmt.Errorf("komponen %s duplikat dalam satu blok: %w", k.NamaKomponen, domain.ErrBadRequest)
		}
		seenKomponen[k.NamaKomponen] = struct{}{}

		if k.Bobot <= 0 || k.Bobot > 100 {
			return domain.Blok{}, nil, nil, fmt.Errorf("bobot komponen %s harus berada di rentang > 0 dan <= 100: %w", k.NamaKomponen, domain.ErrBadRequest)
		}

		minLulus := 60.0
		if k.NamaKomponen == domain.KomponenOSCE {
			minLulus = 70.0
		}
		if k.NilaiMinimalLulus != nil {
			minLulus = *k.NilaiMinimalLulus
		}
		if minLulus < 0 || minLulus > 100 {
			return domain.Blok{}, nil, nil, fmt.Errorf("nilai minimal lulus komponen %s harus di rentang 0–100: %w", k.NamaKomponen, domain.ErrBadRequest)
		}
		if k.NamaKomponen == domain.KomponenOSCE && minLulus < 70.0 {
			return domain.Blok{}, nil, nil, fmt.Errorf("nilai minimal lulus komponen OSCE wajib minimal 70.00: %w", domain.ErrBadRequest)
		}

		isWajib := true
		if k.IsWajib != nil {
			isWajib = *k.IsWajib
		}

		bobotRounded := math.Round(k.Bobot*100) / 100
		minRounded := math.Round(minLulus*100) / 100
		totalBobot += bobotRounded

		komponenList = append(komponenList, domain.BlokKomponen{
			NamaKomponen:      k.NamaKomponen,
			Bobot:             bobotRounded,
			NilaiMinimalLulus: minRounded,
			IsWajib:           isWajib,
		})
	}

	if math.Abs(totalBobot-100.0) > 0.001 {
		return domain.Blok{}, nil, nil, fmt.Errorf("total bobot seluruh komponen blok wajib tepat 100.00 (saat ini: %.2f): %w", totalBobot, domain.ErrBadRequest)
	}

	seenPrereq := make(map[uuid.UUID]struct{}, len(input.PrasyaratIDs))
	prereqList := make([]uuid.UUID, 0, len(input.PrasyaratIDs))
	for _, pid := range input.PrasyaratIDs {
		if selfID != nil && pid == *selfID {
			return domain.Blok{}, nil, nil, fmt.Errorf("blok tidak boleh menjadi prasyarat bagi dirinya sendiri: %w", domain.ErrBadRequest)
		}
		if _, dup := seenPrereq[pid]; !dup {
			seenPrereq[pid] = struct{}{}
			prereqList = append(prereqList, pid)
		}
	}

	return domain.Blok{
		Kode:     kode,
		Nama:     nama,
		SKS:      input.SKS,
		Semester: input.Semester,
	}, komponenList, prereqList, nil
}

func isValidJenisKomponen(k domain.JenisKomponen) bool {
	switch k {
	case domain.KomponenMCQ, domain.KomponenPBL, domain.KomponenSkillsLab, domain.KomponenOSCE:
		return true
	default:
		return false
	}
}

// hasCycle checks if starting from startNode there is a directed path back to startNode.
func hasCycle(startNode uuid.UUID, graph map[uuid.UUID][]uuid.UUID) bool {
	visited := make(map[uuid.UUID]bool)
	var dfs func(curr uuid.UUID) bool
	dfs = func(curr uuid.UUID) bool {
		for _, next := range graph[curr] {
			if next == startNode {
				return true
			}
			if !visited[next] {
				visited[next] = true
				if dfs(next) {
					return true
				}
			}
		}
		return false
	}
	return dfs(startNode)
}
