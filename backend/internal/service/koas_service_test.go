package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

func dateOnly(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

func TestSolveKoasSchedule(t *testing.T) {
	d1, d2, d3 := uuid.New(), uuid.New(), uuid.New()
	r1, r2 := uuid.New(), uuid.New()
	p1, p2, p3 := uuid.New(), uuid.New(), uuid.New()

	depts := []domain.DepartemenKlinik{
		{ID: d1, Kode: "IPD", Nama: "Penyakit Dalam", Wajib: true},
		{ID: d2, Kode: "BDH", Nama: "Bedah", Wajib: true},
		{ID: d3, Kode: "IKA", Nama: "Anak", Wajib: true},
	}
	hospitals := []domain.RumahSakit{
		{ID: r1, Kode: "RS1", Nama: "RS Kariadi"},
		{ID: r2, Kode: "RS2", Nama: "RS Tugurejo"},
	}
	nonOverlapPeriods := []domain.PeriodeRotasi{
		{ID: p1, NamaPeriode: "Gel 1", TanggalMulai: dateOnly("2026-09-01"), TanggalSelesai: dateOnly("2026-10-31")},
		{ID: p2, NamaPeriode: "Gel 2", TanggalMulai: dateOnly("2026-11-01"), TanggalSelesai: dateOnly("2026-12-31")},
		{ID: p3, NamaPeriode: "Gel 3", TanggalMulai: dateOnly("2027-01-01"), TanggalSelesai: dateOnly("2027-02-28")},
	}
	students4 := []domain.Mahasiswa{
		{ID: uuid.New(), NIM: "A12.2022.00001"},
		{ID: uuid.New(), NIM: "A12.2022.00002"},
		{ID: uuid.New(), NIM: "A12.2022.00003"},
		{ID: uuid.New(), NIM: "A12.2022.00004"},
	}

	buildCaps := func(kuota int) []domain.KapasitasRotasi {
		var caps []domain.KapasitasRotasi
		for _, d := range depts {
			for _, rs := range hospitals {
				for _, p := range nonOverlapPeriods {
					caps = append(caps, domain.KapasitasRotasi{
						DepartemenID: d.ID, RumahSakitID: rs.ID, PeriodeID: p.ID, Kuota: kuota,
					})
				}
			}
		}
		return caps
	}

	t.Run("sukses menjadwalkan 4 mahasiswa ke 3 departemen wajib tanpa konflik dan patuh kuota", func(t *testing.T) {
		entries, err := SolveKoasSchedule(context.Background(), students4, depts, nonOverlapPeriods, hospitals, buildCaps(1))
		if err != nil {
			t.Fatalf("expected feasible solution, got err: %v", err)
		}
		if len(entries) != len(students4)*len(depts) {
			t.Fatalf("expected %d entries, got %d", len(students4)*len(depts), len(entries))
		}

		// Verify hard constraints
		mhsDepts := make(map[uuid.UUID]map[uuid.UUID]bool)
		mhsPeriods := make(map[uuid.UUID]map[uuid.UUID]bool)
		slotCount := make(map[string]int)

		for _, e := range entries {
			if mhsDepts[e.MahasiswaID] == nil {
				mhsDepts[e.MahasiswaID] = make(map[uuid.UUID]bool)
				mhsPeriods[e.MahasiswaID] = make(map[uuid.UUID]bool)
			}
			if mhsDepts[e.MahasiswaID][e.DepartemenID] {
				t.Fatalf("duplicate department for student %s", e.MahasiswaID)
			}
			if mhsPeriods[e.MahasiswaID][e.PeriodeID] {
				t.Fatalf("duplicate period for student %s", e.MahasiswaID)
			}
			mhsDepts[e.MahasiswaID][e.DepartemenID] = true
			mhsPeriods[e.MahasiswaID][e.PeriodeID] = true

			key := e.DepartemenID.String() + ":" + e.RumahSakitID.String() + ":" + e.PeriodeID.String()
			slotCount[key]++
			if slotCount[key] > 1 {
				t.Fatalf("quota exceeded on slot %s", key)
			}
		}
	})

	t.Run("gagal 422 jika kuota departemen tidak mencukupi jumlah mahasiswa", func(t *testing.T) {
		// 7 students, max quota per dept = 3 periods * 2 RS * 1 = 6 < 7
		students7 := append(append([]domain.Mahasiswa{}, students4...),
			domain.Mahasiswa{ID: uuid.New()},
			domain.Mahasiswa{ID: uuid.New()},
			domain.Mahasiswa{ID: uuid.New()},
		)
		_, err := SolveKoasSchedule(context.Background(), students7, depts, nonOverlapPeriods, hospitals, buildCaps(1))
		if !errors.Is(err, domain.ErrUnprocessable) {
			t.Fatalf("expected ErrUnprocessable (422), got %v", err)
		}
	})

	t.Run("gagal 422 jika jumlah periode lebih sedikit dari departemen wajib", func(t *testing.T) {
		_, err := SolveKoasSchedule(context.Background(), students4, depts, nonOverlapPeriods[:2], hospitals, buildCaps(2))
		if !errors.Is(err, domain.ErrUnprocessable) {
			t.Fatalf("expected ErrUnprocessable (422), got %v", err)
		}
	})

	t.Run("gagal 422 jika periode memiliki rentang tanggal tumpang tindih (overlap)", func(t *testing.T) {
		overlappingPeriods := []domain.PeriodeRotasi{
			{ID: p1, NamaPeriode: "Gel 1", TanggalMulai: dateOnly("2026-09-01"), TanggalSelesai: dateOnly("2026-10-31")},
			{ID: p2, NamaPeriode: "Gel 2 (Overlap Gel 1)", TanggalMulai: dateOnly("2026-10-15"), TanggalSelesai: dateOnly("2026-12-15")},
			{ID: p3, NamaPeriode: "Gel 3", TanggalMulai: dateOnly("2027-01-01"), TanggalSelesai: dateOnly("2027-02-28")},
		}
		_, err := SolveKoasSchedule(context.Background(), students4, depts, overlappingPeriods, hospitals, buildCaps(2))
		if !errors.Is(err, domain.ErrUnprocessable) {
			t.Fatalf("expected ErrUnprocessable (422) for overlapping periods, got %v", err)
		}
	})
}
