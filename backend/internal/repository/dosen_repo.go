package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type dosenRepo struct {
	db *sql.DB
}

func NewDosenRepository(db *sql.DB) domain.DosenRepository {
	return &dosenRepo{db: db}
}

func (r *dosenRepo) List(ctx context.Context, filter domain.DosenFilter) (domain.PaginatedResult[domain.Dosen], error) {
	whereClause := ""
	args := make([]any, 0, 3)
	idx := 1

	if filter.Search != "" {
		whereClause = fmt.Sprintf("WHERE nip ILIKE $%d OR nama ILIKE $%d OR email ILIKE $%d", idx, idx, idx)
		args = append(args, "%"+filter.Search+"%")
		idx++
	}

	var totalItems int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM dosen %s", whereClause)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalItems); err != nil {
		return domain.PaginatedResult[domain.Dosen]{}, fmt.Errorf("dosenRepo.List count: %w", err)
	}

	offset := (filter.Page - 1) * filter.Limit
	queryArgs := append(append([]any{}, args...), filter.Limit, offset)
	listQuery := fmt.Sprintf(`
		SELECT id, user_id, nip, nama, email, created_at, updated_at
		FROM dosen
		%s
		ORDER BY created_at DESC, nama ASC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1)

	rows, err := r.db.QueryContext(ctx, listQuery, queryArgs...)
	if err != nil {
		return domain.PaginatedResult[domain.Dosen]{}, fmt.Errorf("dosenRepo.List query: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Dosen, 0)
	for rows.Next() {
		var d domain.Dosen
		if err := rows.Scan(&d.ID, &d.UserID, &d.NIP, &d.Nama, &d.Email, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return domain.PaginatedResult[domain.Dosen]{}, fmt.Errorf("dosenRepo.List scan: %w", err)
		}
		items = append(items, d)
	}
	if err := rows.Err(); err != nil {
		return domain.PaginatedResult[domain.Dosen]{}, fmt.Errorf("dosenRepo.List rows: %w", err)
	}

	return domain.PaginatedResult[domain.Dosen]{
		Items:      items,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalItems: totalItems,
		TotalPages: calcTotalPages(totalItems, filter.Limit),
	}, nil
}

func (r *dosenRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Dosen, error) {
	const query = `SELECT id, user_id, nip, nama, email, created_at, updated_at FROM dosen WHERE id = $1`
	var d domain.Dosen
	err := r.db.QueryRowContext(ctx, query, id).Scan(&d.ID, &d.UserID, &d.NIP, &d.Nama, &d.Email, &d.CreatedAt, &d.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("dosenRepo.GetByID: dosen tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("dosenRepo.GetByID: %w", err)
	}
	return &d, nil
}

func (r *dosenRepo) Create(ctx context.Context, input domain.UpsertDosenInput) (*domain.Dosen, error) {
	const query = `
		INSERT INTO dosen (nip, nama, email)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, nip, nama, email, created_at, updated_at
	`
	var d domain.Dosen
	err := r.db.QueryRowContext(ctx, query, input.NIP, input.Nama, input.Email).Scan(
		&d.ID, &d.UserID, &d.NIP, &d.Nama, &d.Email, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, mapPGError("dosenRepo.Create", err)
	}
	return &d, nil
}

func (r *dosenRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpsertDosenInput) (*domain.Dosen, error) {
	const query = `
		UPDATE dosen
		SET nip = $2, nama = $3, email = $4, updated_at = now()
		WHERE id = $1
		RETURNING id, user_id, nip, nama, email, created_at, updated_at
	`
	var d domain.Dosen
	err := r.db.QueryRowContext(ctx, query, id, input.NIP, input.Nama, input.Email).Scan(
		&d.ID, &d.UserID, &d.NIP, &d.Nama, &d.Email, &d.CreatedAt, &d.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("dosenRepo.Update: dosen tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, mapPGError("dosenRepo.Update", err)
	}
	return &d, nil
}

func (r *dosenRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM dosen WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return mapPGError("dosenRepo.Delete", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("dosenRepo.Delete rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("dosenRepo.Delete: dosen tidak ditemukan: %w", domain.ErrNotFound)
	}
	return nil
}
