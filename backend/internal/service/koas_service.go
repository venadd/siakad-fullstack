package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type KoasService struct {
	repo domain.KoasRepository
}

func NewKoasService(repo domain.KoasRepository) *KoasService {
	return &KoasService{repo: repo}
}

func (s *KoasService) GetMasterData(ctx context.Context) (*domain.KoasMasterResponse, error) {
	return s.repo.GetMasterData(ctx)
}

// --- Rumah Sakit ---

func (s *KoasService) ListRumahSakit(ctx context.Context) ([]domain.RumahSakit, error) {
	return s.repo.ListRumahSakit(ctx)
}

func (s *KoasService) CreateRumahSakit(ctx context.Context, input domain.UpsertRumahSakitInput) (*domain.RumahSakit, error) {
	cleaned, err := validateRumahSakit(input)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateRumahSakit(ctx, cleaned)
}

func (s *KoasService) UpdateRumahSakit(ctx context.Context, id uuid.UUID, input domain.UpsertRumahSakitInput) (*domain.RumahSakit, error) {
	cleaned, err := validateRumahSakit(input)
	if err != nil {
		return nil, err
	}
	return s.repo.UpdateRumahSakit(ctx, id, cleaned)
}

func (s *KoasService) DeleteRumahSakit(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteRumahSakit(ctx, id)
}

func validateRumahSakit(input domain.UpsertRumahSakitInput) (domain.UpsertRumahSakitInput, error) {
	kode := strings.TrimSpace(input.Kode)
	nama := strings.TrimSpace(input.Nama)
	kota := strings.TrimSpace(input.Kota)
	if kode == "" || len(kode) > 20 || nama == "" || len(nama) > 150 || kota == "" || len(kota) > 100 {
		return domain.UpsertRumahSakitInput{}, fmt.Errorf("kode, nama, dan kota rumah sakit wajib diisi: %w", domain.ErrBadRequest)
	}
	return domain.UpsertRumahSakitInput{Kode: kode, Nama: nama, Kota: kota}, nil
}

// --- Departemen Klinik ---

func (s *KoasService) ListDepartemen(ctx context.Context) ([]domain.DepartemenKlinik, error) {
	return s.repo.ListDepartemen(ctx)
}

func (s *KoasService) CreateDepartemen(ctx context.Context, input domain.UpsertDepartemenKlinikInput) (*domain.DepartemenKlinik, error) {
	cleaned, err := validateDepartemen(input)
	if err != nil {
		return nil, err
	}
	return s.repo.CreateDepartemen(ctx, cleaned)
}

func (s *KoasService) UpdateDepartemen(ctx context.Context, id uuid.UUID, input domain.UpsertDepartemenKlinikInput) (*domain.DepartemenKlinik, error) {
	cleaned, err := validateDepartemen(input)
	if err != nil {
		return nil, err
	}
	return s.repo.UpdateDepartemen(ctx, id, cleaned)
}

func (s *KoasService) DeleteDepartemen(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteDepartemen(ctx, id)
}

func validateDepartemen(input domain.UpsertDepartemenKlinikInput) (domain.UpsertDepartemenKlinikInput, error) {
	kode := strings.TrimSpace(input.Kode)
	nama := strings.TrimSpace(input.Nama)
	if kode == "" || len(kode) > 20 || nama == "" || len(nama) > 100 || input.DurasiMinggu <= 0 {
		return domain.UpsertDepartemenKlinikInput{}, fmt.Errorf("kode, nama, dan durasi_minggu (> 0) departemen wajib valid: %w", domain.ErrBadRequest)
	}
	return domain.UpsertDepartemenKlinikInput{
		Kode:         kode,
		Nama:         nama,
		DurasiMinggu: input.DurasiMinggu,
		Wajib:        input.Wajib,
	}, nil
}

// --- Periode Rotasi ---

func (s *KoasService) ListPeriode(ctx context.Context) ([]domain.PeriodeRotasi, error) {
	return s.repo.ListPeriode(ctx)
}

func (s *KoasService) CreatePeriode(ctx context.Context, input domain.UpsertPeriodeRotasiInput) (*domain.PeriodeRotasi, error) {
	p, err := validatePeriode(input)
	if err != nil {
		return nil, err
	}
	return s.repo.CreatePeriode(ctx, p)
}

func (s *KoasService) UpdatePeriode(ctx context.Context, id uuid.UUID, input domain.UpsertPeriodeRotasiInput) (*domain.PeriodeRotasi, error) {
	p, err := validatePeriode(input)
	if err != nil {
		return nil, err
	}
	return s.repo.UpdatePeriode(ctx, id, p)
}

func (s *KoasService) DeletePeriode(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeletePeriode(ctx, id)
}

func validatePeriode(input domain.UpsertPeriodeRotasiInput) (domain.PeriodeRotasi, error) {
	nama := strings.TrimSpace(input.NamaPeriode)
	if nama == "" || len(nama) > 50 {
		return domain.PeriodeRotasi{}, fmt.Errorf("nama_periode wajib diisi (maks 50 karakter): %w", domain.ErrBadRequest)
	}
	mulai, err := time.Parse("2006-01-02", strings.TrimSpace(input.TanggalMulai))
	if err != nil {
		return domain.PeriodeRotasi{}, fmt.Errorf("tanggal_mulai harus YYYY-MM-DD: %w", domain.ErrBadRequest)
	}
	selesai, err := time.Parse("2006-01-02", strings.TrimSpace(input.TanggalSelesai))
	if err != nil {
		return domain.PeriodeRotasi{}, fmt.Errorf("tanggal_selesai harus YYYY-MM-DD: %w", domain.ErrBadRequest)
	}
	if selesai.Before(mulai) {
		return domain.PeriodeRotasi{}, fmt.Errorf("tanggal_selesai tidak boleh sebelum tanggal_mulai: %w", domain.ErrBadRequest)
	}
	return domain.PeriodeRotasi{
		NamaPeriode:    nama,
		TanggalMulai:   mulai,
		TanggalSelesai: selesai,
	}, nil
}

// --- Kapasitas Rotasi ---

func (s *KoasService) ListKapasitas(ctx context.Context) ([]domain.KapasitasRotasiDetail, error) {
	return s.repo.ListKapasitas(ctx)
}

func (s *KoasService) UpsertKapasitas(ctx context.Context, input domain.UpsertKapasitasRotasiInput) (*domain.KapasitasRotasi, error) {
	if input.DepartemenID == uuid.Nil || input.RumahSakitID == uuid.Nil || input.PeriodeID == uuid.Nil {
		return nil, fmt.Errorf("departemen_id, rumah_sakit_id, dan periode_id wajib diisi: %w", domain.ErrBadRequest)
	}
	if input.Kuota < 0 {
		return nil, fmt.Errorf("kuota tidak boleh negatif: %w", domain.ErrBadRequest)
	}
	return s.repo.UpsertKapasitas(ctx, input)
}

func (s *KoasService) DeleteKapasitas(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteKapasitas(ctx, id)
}

// --- Jadwal Query & Backtracking CSP Generator ---

func (s *KoasService) ListJadwal(ctx context.Context, filter domain.KoasJadwalFilter) ([]domain.JadwalRotasiKoasDetail, error) {
	return s.repo.ListJadwal(ctx, filter)
}

func (s *KoasService) GenerateJadwal(ctx context.Context, input domain.GenerateKoasInput) (*domain.GenerateKoasResponse, error) {
	if input.Angkatan < 1990 || input.Angkatan > 2100 {
		return nil, fmt.Errorf("angkatan tidak valid: %w", domain.ErrBadRequest)
	}

	var numStudents int
	var numEntries int
	err := s.repo.RunInTx(ctx, func(txRepo domain.KoasTxRepository) error {
		students, err := txRepo.ListActiveMahasiswaByAngkatan(ctx, input.Angkatan)
		if err != nil {
			return err
		}
		if len(students) == 0 {
			return fmt.Errorf("tidak ada mahasiswa berstatus aktif pada angkatan %d: %w", input.Angkatan, domain.ErrBadRequest)
		}

		depts, err := txRepo.ListMandatoryDepartemen(ctx)
		if err != nil {
			return err
		}
		if len(depts) == 0 {
			return fmt.Errorf("belum ada departemen klinik wajib: %w", domain.ErrBadRequest)
		}

		periods, err := txRepo.ListPeriodeByIDs(ctx, input.PeriodeIDs)
		if err != nil {
			return err
		}
		if len(input.PeriodeIDs) > 0 && len(periods) != len(uniqueUUIDs(input.PeriodeIDs)) {
			return fmt.Errorf("satu atau lebih periode_id tidak ditemukan: %w", domain.ErrBadRequest)
		}
		if len(periods) == 0 {
			return fmt.Errorf("belum ada periode rotasi yang tersedia: %w", domain.ErrUnprocessable)
		}

		hospitals, err := txRepo.ListAllRumahSakit(ctx)
		if err != nil {
			return err
		}
		if len(hospitals) == 0 {
			return fmt.Errorf("belum ada master rumah sakit: %w", domain.ErrUnprocessable)
		}

		pIDs := make([]uuid.UUID, len(periods))
		for i, p := range periods {
			pIDs[i] = p.ID
		}
		capacities, err := txRepo.ListKapasitasByPeriodes(ctx, pIDs)
		if err != nil {
			return err
		}

		entries, err := SolveKoasSchedule(ctx, students, depts, periods, hospitals, capacities)
		if err != nil {
			return err
		}

		mhsIDs := make([]uuid.UUID, len(students))
		for i, m := range students {
			mhsIDs[i] = m.ID
		}
		if err := txRepo.DeleteJadwalByMahasiswaIDs(ctx, mhsIDs); err != nil {
			return err
		}
		if err := txRepo.InsertJadwalBatch(ctx, entries); err != nil {
			return err
		}

		numStudents = len(students)
		numEntries = len(entries)
		return nil
	})
	if err != nil {
		return nil, err
	}

	angkatan := input.Angkatan
	jadwal, err := s.repo.ListJadwal(ctx, domain.KoasJadwalFilter{Angkatan: &angkatan})
	if err != nil {
		return nil, err
	}

	return &domain.GenerateKoasResponse{
		Angkatan:        input.Angkatan,
		JumlahMahasiswa: numStudents,
		JumlahJadwal:    numEntries,
		Jadwal:          jadwal,
	}, nil
}

// SolveKoasSchedule models Koas rotation scheduling as a CSP and solves it using
// Backtracking Search with MRV (Minimum Remaining Values) and LCV (Least Constraining Value)
// plus forward checking of hospital quotas and non-overlapping period date intervals.
func SolveKoasSchedule(
	ctx context.Context,
	students []domain.Mahasiswa,
	depts []domain.DepartemenKlinik,
	periods []domain.PeriodeRotasi,
	hospitals []domain.RumahSakit,
	capacities []domain.KapasitasRotasi,
) ([]domain.JadwalRotasiKoas, error) {
	numM := len(students)
	numD := len(depts)
	numP := len(periods)
	numR := len(hospitals)

	if numP < numD {
		return nil, fmt.Errorf("jumlah periode (%d) tidak mencukupi untuk %d departemen wajib: %w",
			numP, numD, domain.ErrUnprocessable)
	}

	maxNonOverlap := maxNonOverlappingPeriods(periods)
	if maxNonOverlap < numD {
		return nil, fmt.Errorf("periode yang dipilih memiliki jadwal tanggal tumpang tindih; maksimal hanya %d periode non-overlap untuk %d departemen wajib: %w",
			maxNonOverlap, numD, domain.ErrUnprocessable)
	}

	deptIdxByID := make(map[uuid.UUID]int, numD)
	for i, d := range depts {
		deptIdxByID[d.ID] = i
	}
	rsIdxByID := make(map[uuid.UUID]int, numR)
	for i, rs := range hospitals {
		rsIdxByID[rs.ID] = i
	}
	perIdxByID := make(map[uuid.UUID]int, numP)
	for i, p := range periods {
		perIdxByID[p.ID] = i
	}

	// remQuota[d][r][p]
	remQuota := make([][][]int, numD)
	deptTotalQuota := make([]int, numD)
	for d := 0; d < numD; d++ {
		remQuota[d] = make([][]int, numR)
		for r := 0; r < numR; r++ {
			remQuota[d][r] = make([]int, numP)
		}
	}

	for _, capRow := range capacities {
		dIdx, okD := deptIdxByID[capRow.DepartemenID]
		rIdx, okR := rsIdxByID[capRow.RumahSakitID]
		pIdx, okP := perIdxByID[capRow.PeriodeID]
		if okD && okR && okP && capRow.Kuota > 0 {
			remQuota[dIdx][rIdx][pIdx] = capRow.Kuota
			deptTotalQuota[dIdx] += capRow.Kuota
		}
	}

	// Pre-check department quota feasibility
	for d := 0; d < numD; d++ {
		if deptTotalQuota[d] < numM {
			return nil, fmt.Errorf("kuota rotasi untuk departemen %s (%d) tidak mencukupi untuk %d mahasiswa aktif: %w",
				depts[d].Nama, deptTotalQuota[d], numM, domain.ErrUnprocessable)
		}
	}

	// Precompute period date overlap matrix
	overlaps := make([][]bool, numP)
	for i := 0; i < numP; i++ {
		overlaps[i] = make([]bool, numP)
		for j := 0; j < numP; j++ {
			overlaps[i][j] = periodsOverlap(periods[i], periods[j])
		}
	}

	totalVars := numM * numD
	assigned := make([]bool, totalVars)
	assignP := make([]int, totalVars)
	assignR := make([]int, totalVars)
	studentPeriods := make([][]int, numM)

	type candidate struct {
		pIdx  int
		rIdx  int
		quota int
	}

	isPeriodValidForStudent := func(mIdx, pIdx int) bool {
		for _, usedP := range studentPeriods[mIdx] {
			if usedP == pIdx || overlaps[usedP][pIdx] {
				return false
			}
		}
		return true
	}

	getCandidates := func(mIdx, dIdx int) []candidate {
		var cands []candidate
		for pIdx := 0; pIdx < numP; pIdx++ {
			if !isPeriodValidForStudent(mIdx, pIdx) {
				continue
			}
			for rIdx := 0; rIdx < numR; rIdx++ {
				q := remQuota[dIdx][rIdx][pIdx]
				if q > 0 {
					cands = append(cands, candidate{pIdx: pIdx, rIdx: rIdx, quota: q})
				}
			}
		}
		// LCV: prefer slots with highest remaining quota first
		sort.Slice(cands, func(i, j int) bool {
			if cands[i].quota != cands[j].quota {
				return cands[i].quota > cands[j].quota
			}
			if cands[i].pIdx != cands[j].pIdx {
				return cands[i].pIdx < cands[j].pIdx
			}
			return cands[i].rIdx < cands[j].rIdx
		})
		return cands
	}

	const maxSteps = 250000
	steps := 0

	var backtrack func(depth int) (bool, error)
	backtrack = func(depth int) (bool, error) {
		if depth == totalVars {
			return true, nil
		}
		if err := ctx.Err(); err != nil {
			return false, fmt.Errorf("penjadwalan koas dibatalkan: %w", domain.ErrUnprocessable)
		}
		steps++
		if steps > maxSteps {
			return false, fmt.Errorf("pencarian jadwal melebihi batas iterasi tanpa solusi yang valid: %w", domain.ErrUnprocessable)
		}

		// MRV heuristic: select unassigned (mIdx, dIdx) with minimum valid candidates
		bestVar := -1
		var bestCands []candidate

		for v := 0; v < totalVars; v++ {
			if assigned[v] {
				continue
			}
			mIdx := v / numD
			dIdx := v % numD
			cands := getCandidates(mIdx, dIdx)
			if len(cands) == 0 {
				return false, nil // Forward-checking prune
			}
			if bestVar == -1 || len(cands) < len(bestCands) {
				bestVar = v
				bestCands = cands
				if len(bestCands) == 1 {
					break
				}
			}
		}

		mIdx := bestVar / numD
		dIdx := bestVar % numD

		for _, cand := range bestCands {
			assigned[bestVar] = true
			assignP[bestVar] = cand.pIdx
			assignR[bestVar] = cand.rIdx
			remQuota[dIdx][cand.rIdx][cand.pIdx]--
			studentPeriods[mIdx] = append(studentPeriods[mIdx], cand.pIdx)

			ok, err := backtrack(depth + 1)
			if err != nil {
				return false, err
			}
			if ok {
				return true, nil
			}

			// Undo assignment
			studentPeriods[mIdx] = studentPeriods[mIdx][:len(studentPeriods[mIdx])-1]
			remQuota[dIdx][cand.rIdx][cand.pIdx]++
			assigned[bestVar] = false
		}

		return false, nil
	}

	solved, err := backtrack(0)
	if err != nil {
		return nil, err
	}
	if !solved {
		return nil, fmt.Errorf("tidak ditemukan kombinasi jadwal rotasi koas yang memenuhi seluruh kuota rumah sakit dan periode tanpa konflik untuk %d mahasiswa: %w",
			numM, domain.ErrUnprocessable)
	}

	results := make([]domain.JadwalRotasiKoas, 0, totalVars)
	for v := 0; v < totalVars; v++ {
		mIdx := v / numD
		dIdx := v % numD
		results = append(results, domain.JadwalRotasiKoas{
			MahasiswaID:  students[mIdx].ID,
			DepartemenID: depts[dIdx].ID,
			RumahSakitID: hospitals[assignR[v]].ID,
			PeriodeID:    periods[assignP[v]].ID,
		})
	}
	return results, nil
}

func periodsOverlap(a, b domain.PeriodeRotasi) bool {
	return !a.TanggalSelesai.Before(b.TanggalMulai) && !b.TanggalSelesai.Before(a.TanggalMulai)
}

func maxNonOverlappingPeriods(periods []domain.PeriodeRotasi) int {
	if len(periods) == 0 {
		return 0
	}
	sorted := append([]domain.PeriodeRotasi(nil), periods...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].TanggalSelesai.Before(sorted[j].TanggalSelesai)
	})
	count := 1
	lastEnd := sorted[0].TanggalSelesai
	for i := 1; i < len(sorted); i++ {
		if sorted[i].TanggalMulai.After(lastEnd) {
			count++
			lastEnd = sorted[i].TanggalSelesai
		}
	}
	return count
}

func uniqueUUIDs(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	return out
}
