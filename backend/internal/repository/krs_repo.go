package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type krsRepo struct {
	db *sql.DB
}

func NewKrsRepository(db *sql.DB) domain.KrsRepository {
	return &krsRepo{db: db}
}

func (r *krsRepo) RunInTx(ctx context.Context, fn func(txRepo domain.KrsTxRepository) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("krsRepo.RunInTx begin: %w", err)
	}
	defer tx.Rollback()

	if err := fn(&krsTxRepo{tx: tx}); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("krsRepo.RunInTx commit: %w", err)
	}
	return nil
}

func (r *krsRepo) ListByMahasiswa(ctx context.Context, mahasiswaID uuid.UUID, tahunAkademikID *uuid.UUID, semesterAmbil *int) ([]domain.KrsBlokDetail, error) {
	conditions := []string{"k.mahasiswa_id = $1"}
	args := []any{mahasiswaID}
	idx := 2

	if tahunAkademikID != nil {
		conditions = append(conditions, fmt.Sprintf("k.tahun_akademik_id = $%d", idx))
		args = append(args, *tahunAkademikID)
		idx++
	}
	if semesterAmbil != nil {
		conditions = append(conditions, fmt.Sprintf("k.semester_ambil = $%d", idx))
		args = append(args, *semesterAmbil)
		idx++
	}

	query := fmt.Sprintf(`
		SELECT
			k.id, k.mahasiswa_id, k.blok_id, k.tahun_akademik_id,
			k.semester_ambil, k.attempt_ke, k.nilai_akhir, k.nilai_huruf,
			k.status, k.is_locked, k.version, k.created_at, k.updated_at,
			b.kode, b.nama, b.sks, b.semester,
			ta.kode, m.nim, m.nama
		FROM krs_blok k
		JOIN blok b ON b.id = k.blok_id
		JOIN tahun_akademik ta ON ta.id = k.tahun_akademik_id
		JOIN mahasiswa m ON m.id = k.mahasiswa_id
		WHERE %s
		ORDER BY k.semester_ambil ASC, b.kode ASC, k.attempt_ke DESC
	`, strings.Join(conditions, " AND "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("krsRepo.ListByMahasiswa query: %w", err)
	}
	defer rows.Close()

	items := make([]domain.KrsBlokDetail, 0)
	for rows.Next() {
		var d domain.KrsBlokDetail
		if err := rows.Scan(
			&d.ID, &d.MahasiswaID, &d.BlokID, &d.TahunAkademikID,
			&d.SemesterAmbil, &d.AttemptKe, &d.NilaiAkhir, &d.NilaiHuruf,
			&d.Status, &d.IsLocked, &d.Version, &d.CreatedAt, &d.UpdatedAt,
			&d.BlokKode, &d.BlokNama, &d.SKS, &d.BlokSemester,
			&d.TahunAkademikKode, &d.MahasiswaNIM, &d.MahasiswaNama,
		); err != nil {
			return nil, fmt.Errorf("krsRepo.ListByMahasiswa scan: %w", err)
		}
		items = append(items, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("krsRepo.ListByMahasiswa rows: %w", err)
	}
	return items, nil
}

func (r *krsRepo) GetPassedBlokIDs(ctx context.Context, mahasiswaID uuid.UUID) (map[uuid.UUID]bool, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT blok_id
		FROM krs_blok
		WHERE mahasiswa_id = $1 AND status = 'LULUS'
	`, mahasiswaID)
	if err != nil {
		return nil, fmt.Errorf("krsRepo.GetPassedBlokIDs: %w", err)
	}
	defer rows.Close()

	passed := make(map[uuid.UUID]bool)
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("krsRepo.GetPassedBlokIDs scan: %w", err)
		}
		passed[id] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("krsRepo.GetPassedBlokIDs rows: %w", err)
	}
	return passed, nil
}

func (r *krsRepo) GetLatestAttemptMap(ctx context.Context, mahasiswaID uuid.UUID) (map[uuid.UUID]domain.KrsBlok, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT ON (blok_id)
			id, mahasiswa_id, blok_id, tahun_akademik_id,
			semester_ambil, attempt_ke, nilai_akhir, nilai_huruf,
			status, is_locked, version, created_at, updated_at
		FROM krs_blok
		WHERE mahasiswa_id = $1
		ORDER BY blok_id, attempt_ke DESC
	`, mahasiswaID)
	if err != nil {
		return nil, fmt.Errorf("krsRepo.GetLatestAttemptMap: %w", err)
	}
	defer rows.Close()

	result := make(map[uuid.UUID]domain.KrsBlok)
	for rows.Next() {
		var k domain.KrsBlok
		if err := rows.Scan(
			&k.ID, &k.MahasiswaID, &k.BlokID, &k.TahunAkademikID,
			&k.SemesterAmbil, &k.AttemptKe, &k.NilaiAkhir, &k.NilaiHuruf,
			&k.Status, &k.IsLocked, &k.Version, &k.CreatedAt, &k.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("krsRepo.GetLatestAttemptMap scan: %w", err)
		}
		result[k.BlokID] = k
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("krsRepo.GetLatestAttemptMap rows: %w", err)
	}
	return result, nil
}

type krsTxRepo struct {
	tx *sql.Tx
}

func (r *krsTxRepo) GetMahasiswaForUpdate(ctx context.Context, id uuid.UUID) (*domain.Mahasiswa, error) {
	const query = `
		SELECT id, user_id, nim, nama, email, angkatan, status, created_at, updated_at
		FROM mahasiswa
		WHERE id = $1
		FOR UPDATE
	`
	var m domain.Mahasiswa
	err := r.tx.QueryRowContext(ctx, query, id).Scan(
		&m.ID, &m.UserID, &m.NIM, &m.Nama, &m.Email, &m.Angkatan, &m.Status, &m.CreatedAt, &m.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("krsTxRepo.GetMahasiswaForUpdate: mahasiswa tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("krsTxRepo.GetMahasiswaForUpdate: %w", err)
	}
	return &m, nil
}

func (r *krsTxRepo) GetBlokByID(ctx context.Context, id uuid.UUID) (*domain.Blok, error) {
	const query = `SELECT id, kode, nama, sks, semester, created_at, updated_at FROM blok WHERE id = $1`
	var b domain.Blok
	err := r.tx.QueryRowContext(ctx, query, id).Scan(&b.ID, &b.Kode, &b.Nama, &b.SKS, &b.Semester, &b.CreatedAt, &b.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("krsTxRepo.GetBlokByID: blok tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("krsTxRepo.GetBlokByID: %w", err)
	}
	return &b, nil
}

func (r *krsTxRepo) GetTahunAkademikByID(ctx context.Context, id uuid.UUID) (*domain.TahunAkademik, error) {
	const query = `
		SELECT id, kode, tahun_mulai, tahun_selesai, semester, tanggal_mulai, tanggal_selesai, is_aktif, created_at
		FROM tahun_akademik WHERE id = $1
	`
	var ta domain.TahunAkademik
	err := r.tx.QueryRowContext(ctx, query, id).Scan(
		&ta.ID, &ta.Kode, &ta.TahunMulai, &ta.TahunSelesai, &ta.Semester,
		&ta.TanggalMulai, &ta.TanggalSelesai, &ta.IsAktif, &ta.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("krsTxRepo.GetTahunAkademikByID: tahun akademik tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("krsTxRepo.GetTahunAkademikByID: %w", err)
	}
	return &ta, nil
}

func (r *krsTxRepo) GetPrasyaratStatusForMahasiswa(ctx context.Context, mahasiswaID, blokID uuid.UUID) ([]string, error) {
	const query = `
		SELECT p.kode
		FROM blok_prasyarat bp
		JOIN blok p ON p.id = bp.prasyarat_blok_id
		WHERE bp.blok_id = $2
		  AND NOT EXISTS (
			SELECT 1 FROM krs_blok k
			WHERE k.mahasiswa_id = $1
			  AND k.blok_id = bp.prasyarat_blok_id
			  AND k.status = 'LULUS'
		  )
		ORDER BY p.kode ASC
	`
	rows, err := r.tx.QueryContext(ctx, query, mahasiswaID, blokID)
	if err != nil {
		return nil, fmt.Errorf("krsTxRepo.GetPrasyaratStatusForMahasiswa query: %w", err)
	}
	defer rows.Close()

	missing := make([]string, 0)
	for rows.Next() {
		var kode string
		if err := rows.Scan(&kode); err != nil {
			return nil, fmt.Errorf("krsTxRepo.GetPrasyaratStatusForMahasiswa scan: %w", err)
		}
		missing = append(missing, kode)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("krsTxRepo.GetPrasyaratStatusForMahasiswa rows: %w", err)
	}
	return missing, nil
}

func (r *krsTxRepo) GetBlokAttempts(ctx context.Context, mahasiswaID, blokID uuid.UUID) ([]domain.KrsBlok, error) {
	const query = `
		SELECT id, mahasiswa_id, blok_id, tahun_akademik_id, semester_ambil, attempt_ke, nilai_akhir, nilai_huruf, status, is_locked, version, created_at, updated_at
		FROM krs_blok
		WHERE mahasiswa_id = $1 AND blok_id = $2
		ORDER BY attempt_ke ASC
	`
	rows, err := r.tx.QueryContext(ctx, query, mahasiswaID, blokID)
	if err != nil {
		return nil, fmt.Errorf("krsTxRepo.GetBlokAttempts query: %w", err)
	}
	defer rows.Close()

	attempts := make([]domain.KrsBlok, 0)
	for rows.Next() {
		var k domain.KrsBlok
		if err := rows.Scan(
			&k.ID, &k.MahasiswaID, &k.BlokID, &k.TahunAkademikID,
			&k.SemesterAmbil, &k.AttemptKe, &k.NilaiAkhir, &k.NilaiHuruf,
			&k.Status, &k.IsLocked, &k.Version, &k.CreatedAt, &k.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("krsTxRepo.GetBlokAttempts scan: %w", err)
		}
		attempts = append(attempts, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("krsTxRepo.GetBlokAttempts rows: %w", err)
	}
	return attempts, nil
}

func (r *krsTxRepo) GetTotalSKSInSemester(ctx context.Context, mahasiswaID, tahunAkademikID uuid.UUID, semesterAmbil int) (int, error) {
	const query = `
		SELECT COALESCE(SUM(b.sks), 0)
		FROM krs_blok k
		JOIN blok b ON b.id = k.blok_id
		WHERE k.mahasiswa_id = $1 AND k.tahun_akademik_id = $2 AND k.semester_ambil = $3
	`
	var total int
	if err := r.tx.QueryRowContext(ctx, query, mahasiswaID, tahunAkademikID, semesterAmbil).Scan(&total); err != nil {
		return 0, fmt.Errorf("krsTxRepo.GetTotalSKSInSemester: %w", err)
	}
	return total, nil
}

func (r *krsTxRepo) InsertKrsBlok(ctx context.Context, krs domain.KrsBlok) (*domain.KrsBlok, error) {
	const query = `
		INSERT INTO krs_blok (mahasiswa_id, blok_id, tahun_akademik_id, semester_ambil, attempt_ke, status, is_locked, version)
		VALUES ($1, $2, $3, $4, $5, 'BELUM_DINILAI', false, 1)
		RETURNING id, mahasiswa_id, blok_id, tahun_akademik_id, semester_ambil, attempt_ke, nilai_akhir, nilai_huruf, status, is_locked, version, created_at, updated_at
	`
	var created domain.KrsBlok
	err := r.tx.QueryRowContext(ctx, query, krs.MahasiswaID, krs.BlokID, krs.TahunAkademikID, krs.SemesterAmbil, krs.AttemptKe).Scan(
		&created.ID, &created.MahasiswaID, &created.BlokID, &created.TahunAkademikID,
		&created.SemesterAmbil, &created.AttemptKe, &created.NilaiAkhir, &created.NilaiHuruf,
		&created.Status, &created.IsLocked, &created.Version, &created.CreatedAt, &created.UpdatedAt,
	)
	if err != nil {
		return nil, mapPGError("krsTxRepo.InsertKrsBlok", err)
	}
	return &created, nil
}
