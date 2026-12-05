package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type fakeBlokRepo struct {
	existsAll bool
	graph     map[uuid.UUID][]uuid.UUID
}

func (f *fakeBlokRepo) List(_ context.Context, _ domain.BlokFilter) (domain.PaginatedResult[domain.Blok], error) {
	return domain.PaginatedResult[domain.Blok]{}, nil
}
func (f *fakeBlokRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Blok, error) {
	return &domain.Blok{ID: id}, nil
}
func (f *fakeBlokRepo) ExistsAll(_ context.Context, _ []uuid.UUID) (bool, error) {
	return f.existsAll, nil
}
func (f *fakeBlokRepo) GetPrerequisiteGraph(_ context.Context) (map[uuid.UUID][]uuid.UUID, error) {
	return f.graph, nil
}
func (f *fakeBlokRepo) CreateWithDetails(_ context.Context, b domain.Blok, k []domain.BlokKomponen, p []uuid.UUID) (*domain.Blok, error) {
	b.ID = uuid.New()
	b.Komponen = k
	b.PrasyaratIDs = p
	return &b, nil
}
func (f *fakeBlokRepo) UpdateWithDetails(_ context.Context, id uuid.UUID, b domain.Blok, k []domain.BlokKomponen, p []uuid.UUID) (*domain.Blok, error) {
	b.ID = id
	b.Komponen = k
	b.PrasyaratIDs = p
	return &b, nil
}
func (f *fakeBlokRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }

func TestBlokService_ValidationAndCyclePrevention(t *testing.T) {
	min60 := 60.0
	min65 := 65.0
	min70 := 70.0

	t.Run("gagal total bobot tidak sama dengan 100", func(t *testing.T) {
		svc := NewBlokService(&fakeBlokRepo{existsAll: true})
		_, err := svc.Create(context.Background(), domain.UpsertBlokInput{
			Kode: "BLK-X", Nama: "Test", SKS: 4, Semester: 1,
			Komponen: []domain.KomponenInput{
				{NamaKomponen: domain.KomponenMCQ, Bobot: 50, NilaiMinimalLulus: &min60},
				{NamaKomponen: domain.KomponenOSCE, Bobot: 40, NilaiMinimalLulus: &min70},
			},
		})
		if !errors.Is(err, domain.ErrBadRequest) {
			t.Fatalf("expected ErrBadRequest for total weight 90, got %v", err)
		}
	})

	t.Run("gagal komponen OSCE nilai minimal < 70", func(t *testing.T) {
		svc := NewBlokService(&fakeBlokRepo{existsAll: true})
		_, err := svc.Create(context.Background(), domain.UpsertBlokInput{
			Kode: "BLK-X", Nama: "Test", SKS: 4, Semester: 1,
			Komponen: []domain.KomponenInput{
				{NamaKomponen: domain.KomponenMCQ, Bobot: 60, NilaiMinimalLulus: &min60},
				{NamaKomponen: domain.KomponenOSCE, Bobot: 40, NilaiMinimalLulus: &min65},
			},
		})
		if !errors.Is(err, domain.ErrBadRequest) {
			t.Fatalf("expected ErrBadRequest when OSCE min < 70, got %v", err)
		}
	})

	t.Run("gagal siklus prasyarat blok (A -> B -> A)", func(t *testing.T) {
		idA := uuid.New()
		idB := uuid.New()
		svc := NewBlokService(&fakeBlokRepo{
			existsAll: true,
			graph: map[uuid.UUID][]uuid.UUID{
				idB: {idA},
			},
		})
		_, err := svc.Update(context.Background(), idA, domain.UpsertBlokInput{
			Kode: "BLK-A", Nama: "Blok A", SKS: 4, Semester: 1,
			PrasyaratIDs: []uuid.UUID{idB},
			Komponen: []domain.KomponenInput{
				{NamaKomponen: domain.KomponenMCQ, Bobot: 100, NilaiMinimalLulus: &min60},
			},
		})
		if !errors.Is(err, domain.ErrBadRequest) {
			t.Fatalf("expected ErrBadRequest on prerequisite cycle, got %v", err)
		}
	})
}
