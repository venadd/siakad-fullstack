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

type mahasiswaRepo struct {
	db *sql.DB
}

func NewMahasiswaRepository(db *sql.DB) domain.MahasiswaRepository {
	return &mahasiswaRepo{db: db}
}

func (r *mahasiswaRepo) List(ctx context.Context, filter domain.MahasiswaFilter) (domain.PaginatedResult[domain.Mahasiswa], error) {
	conditions := make([]string, 0, 3)
	args := make([]any, 0, 5)
	idx := 1

	if filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(nim ILIKE $%d OR nama ILIKE $%d OR email ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+filter.Search+"%")
		idx++
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("status = $%d", idx))
		args = append(args, filter.Status)
		idx++
	}
	if filter.Angkatan != nil {
		conditions = append(conditions, fmt.Sprintf("angkatan = $%d", idx))
		args = append(args, *filter.Angkatan)
		idx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM mahasiswa %s", whereClause)
	var totalItems int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalItems); err != nil {
		return domain.PaginatedResult[domain.Mahasiswa]{}, fmt.Errorf("mahasiswaRepo.List count: %w", err)
	}

	offset := (filter.Page - 1) * filter.Limit
	queryArgs := append(append([]any{}, args...), filter.Limit, offset)
	listQuery := fmt.Sprintf(`
		SELECT id, user_id, nim, nama, email, angkatan, status, created_at, updated_at
		FROM mahasiswa
		%s
		ORDER BY created_at DESC, nim ASC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1)

	rows, err := r.db.QueryContext(ctx, listQuery, queryArgs...)
	if err != nil {
		return domain.PaginatedResult[domain.Mahasiswa]{}, fmt.Errorf("mahasiswaRepo.List query: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Mahasiswa, 0)
	for rows.Next() {
		var m domain.Mahasiswa
		if err := rows.Scan(&m.ID, &m.UserID, &m.NIM, &m.Nama, &m.Email, &m.Angkatan, &m.Status, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return domain.PaginatedResult[domain.Mahasiswa]{}, fmt.Errorf("mahasiswaRepo.List scan: %w", err)
		}
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return domain.PaginatedResult[domain.Mahasiswa]{}, fmt.Errorf("mahasiswaRepo.List rows: %w", err)
	}

	return domain.PaginatedResult[domain.Mahasiswa]{
		Items:      items,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalItems: totalItems,
		TotalPages: calcTotalPages(totalItems, filter.Limit),
	}, nil
}

func (r *mahasiswaRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Mahasiswa, error) {
	const query = `
		SELECT id, user_id, nim, nama, email, angkatan, status, created_at, updated_at
		FROM mahasiswa
		WHERE id = $1
	`
	var m domain.Mahasiswa
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&m.ID, &m.UserID, &m.NIM, &m.Nama, &m.Email, &m.Angkatan, &m.Status, &m.CreatedAt, &m.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("mahasiswaRepo.GetByID: mahasiswa tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("mahasiswaRepo.GetByID: %w", err)
	}
	return &m, nil
}

func (r *mahasiswaRepo) Create(ctx context.Context, input domain.CreateMahasiswaInput) (*domain.Mahasiswa, error) {
	const query = `
		INSERT INTO mahasiswa (nim, nama, email, angkatan, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, nim, nama, email, angkatan, status, created_at, updated_at
	`
	var m domain.Mahasiswa
	err := r.db.QueryRowContext(ctx, query, input.NIM, input.Nama, input.Email, input.Angkatan, input.Status).Scan(
		&m.ID, &m.UserID, &m.NIM, &m.Nama, &m.Email, &m.Angkatan, &m.Status, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, mapPGError("mahasiswaRepo.Create", err)
	}
	return &m, nil
}

func (r *mahasiswaRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateMahasiswaInput) (*domain.Mahasiswa, error) {
	const query = `
		UPDATE mahasiswa
		SET nim = $2, nama = $3, email = $4, angkatan = $5, status = $6, updated_at = now()
		WHERE id = $1
		RETURNING id, user_id, nim, nama, email, angkatan, status, created_at, updated_at
	`
	var m domain.Mahasiswa
	err := r.db.QueryRowContext(ctx, query, id, input.NIM, input.Nama, input.Email, input.Angkatan, input.Status).Scan(
		&m.ID, &m.UserID, &m.NIM, &m.Nama, &m.Email, &m.Angkatan, &m.Status, &m.CreatedAt, &m.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("mahasiswaRepo.Update: mahasiswa tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, mapPGError("mahasiswaRepo.Update", err)
	}
	return &m, nil
}

func (r *mahasiswaRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM mahasiswa WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return mapPGError("mahasiswaRepo.Delete", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("mahasiswaRepo.Delete rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("mahasiswaRepo.Delete: mahasiswa tidak ditemukan: %w", domain.ErrNotFound)
	}
	return nil
}
