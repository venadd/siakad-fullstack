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

type tahunAkademikRepo struct {
	db *sql.DB
}

func NewTahunAkademikRepository(db *sql.DB) domain.TahunAkademikRepository {
	return &tahunAkademikRepo{db: db}
}

func (r *tahunAkademikRepo) List(ctx context.Context, filter domain.TahunAkademikFilter) (domain.PaginatedResult[domain.TahunAkademik], error) {
	conditions := make([]string, 0, 2)
	args := make([]any, 0, 4)
	idx := 1

	if filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("kode ILIKE $%d", idx))
		args = append(args, "%"+filter.Search+"%")
		idx++
	}
	if filter.IsAktif != nil {
		conditions = append(conditions, fmt.Sprintf("is_aktif = $%d", idx))
		args = append(args, *filter.IsAktif)
		idx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var totalItems int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM tahun_akademik %s", whereClause)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalItems); err != nil {
		return domain.PaginatedResult[domain.TahunAkademik]{}, fmt.Errorf("tahunAkademikRepo.List count: %w", err)
	}

	offset := (filter.Page - 1) * filter.Limit
	queryArgs := append(append([]any{}, args...), filter.Limit, offset)
	listQuery := fmt.Sprintf(`
		SELECT id, kode, tahun_mulai, tahun_selesai, semester, tanggal_mulai, tanggal_selesai, is_aktif, created_at
		FROM tahun_akademik
		%s
		ORDER BY tahun_mulai DESC, semester DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1)

	rows, err := r.db.QueryContext(ctx, listQuery, queryArgs...)
	if err != nil {
		return domain.PaginatedResult[domain.TahunAkademik]{}, fmt.Errorf("tahunAkademikRepo.List query: %w", err)
	}
	defer rows.Close()

	items := make([]domain.TahunAkademik, 0)
	for rows.Next() {
		var ta domain.TahunAkademik
		if err := rows.Scan(&ta.ID, &ta.Kode, &ta.TahunMulai, &ta.TahunSelesai, &ta.Semester, &ta.TanggalMulai, &ta.TanggalSelesai, &ta.IsAktif, &ta.CreatedAt); err != nil {
			return domain.PaginatedResult[domain.TahunAkademik]{}, fmt.Errorf("tahunAkademikRepo.List scan: %w", err)
		}
		items = append(items, ta)
	}
	if err := rows.Err(); err != nil {
		return domain.PaginatedResult[domain.TahunAkademik]{}, fmt.Errorf("tahunAkademikRepo.List rows: %w", err)
	}

	return domain.PaginatedResult[domain.TahunAkademik]{
		Items:      items,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalItems: totalItems,
		TotalPages: calcTotalPages(totalItems, filter.Limit),
	}, nil
}

func (r *tahunAkademikRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.TahunAkademik, error) {
	const query = `
		SELECT id, kode, tahun_mulai, tahun_selesai, semester, tanggal_mulai, tanggal_selesai, is_aktif, created_at
		FROM tahun_akademik
		WHERE id = $1
	`
	var ta domain.TahunAkademik
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&ta.ID, &ta.Kode, &ta.TahunMulai, &ta.TahunSelesai, &ta.Semester, &ta.TanggalMulai, &ta.TanggalSelesai, &ta.IsAktif, &ta.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("tahunAkademikRepo.GetByID: tahun akademik tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("tahunAkademikRepo.GetByID: %w", err)
	}
	return &ta, nil
}

func (r *tahunAkademikRepo) Create(ctx context.Context, input domain.TahunAkademik) (*domain.TahunAkademik, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("tahunAkademikRepo.Create begin tx: %w", err)
	}
	defer tx.Rollback()

	if input.IsAktif {
		if _, err := tx.ExecContext(ctx, `UPDATE tahun_akademik SET is_aktif = false WHERE is_aktif = true`); err != nil {
			return nil, fmt.Errorf("tahunAkademikRepo.Create deactivate others: %w", err)
		}
	}

	const query = `
		INSERT INTO tahun_akademik (kode, tahun_mulai, tahun_selesai, semester, tanggal_mulai, tanggal_selesai, is_aktif)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, kode, tahun_mulai, tahun_selesai, semester, tanggal_mulai, tanggal_selesai, is_aktif, created_at
	`
	var ta domain.TahunAkademik
	err = tx.QueryRowContext(ctx, query, input.Kode, input.TahunMulai, input.TahunSelesai, input.Semester, input.TanggalMulai, input.TanggalSelesai, input.IsAktif).Scan(
		&ta.ID, &ta.Kode, &ta.TahunMulai, &ta.TahunSelesai, &ta.Semester, &ta.TanggalMulai, &ta.TanggalSelesai, &ta.IsAktif, &ta.CreatedAt,
	)
	if err != nil {
		return nil, mapPGError("tahunAkademikRepo.Create", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("tahunAkademikRepo.Create commit: %w", err)
	}
	return &ta, nil
}

func (r *tahunAkademikRepo) Update(ctx context.Context, id uuid.UUID, input domain.TahunAkademik) (*domain.TahunAkademik, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("tahunAkademikRepo.Update begin tx: %w", err)
	}
	defer tx.Rollback()

	if input.IsAktif {
		if _, err := tx.ExecContext(ctx, `UPDATE tahun_akademik SET is_aktif = false WHERE is_aktif = true AND id <> $1`, id); err != nil {
			return nil, fmt.Errorf("tahunAkademikRepo.Update deactivate others: %w", err)
		}
	}

	const query = `
		UPDATE tahun_akademik
		SET kode = $2, tahun_mulai = $3, tahun_selesai = $4, semester = $5, tanggal_mulai = $6, tanggal_selesai = $7, is_aktif = $8
		WHERE id = $1
		RETURNING id, kode, tahun_mulai, tahun_selesai, semester, tanggal_mulai, tanggal_selesai, is_aktif, created_at
	`
	var ta domain.TahunAkademik
	err = tx.QueryRowContext(ctx, query, id, input.Kode, input.TahunMulai, input.TahunSelesai, input.Semester, input.TanggalMulai, input.TanggalSelesai, input.IsAktif).Scan(
		&ta.ID, &ta.Kode, &ta.TahunMulai, &ta.TahunSelesai, &ta.Semester, &ta.TanggalMulai, &ta.TanggalSelesai, &ta.IsAktif, &ta.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("tahunAkademikRepo.Update: tahun akademik tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, mapPGError("tahunAkademikRepo.Update", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("tahunAkademikRepo.Update commit: %w", err)
	}
	return &ta, nil
}

func (r *tahunAkademikRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM tahun_akademik WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return mapPGError("tahunAkademikRepo.Delete", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("tahunAkademikRepo.Delete rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("tahunAkademikRepo.Delete: tahun akademik tidak ditemukan: %w", domain.ErrNotFound)
	}
	return nil
}
