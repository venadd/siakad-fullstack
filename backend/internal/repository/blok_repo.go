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

type blokRepo struct {
	db *sql.DB
}

func NewBlokRepository(db *sql.DB) domain.BlokRepository {
	return &blokRepo{db: db}
}

func (r *blokRepo) List(ctx context.Context, filter domain.BlokFilter) (domain.PaginatedResult[domain.Blok], error) {
	conditions := make([]string, 0, 2)
	args := make([]any, 0, 4)
	idx := 1

	if filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(kode ILIKE $%d OR nama ILIKE $%d)", idx, idx))
		args = append(args, "%"+filter.Search+"%")
		idx++
	}
	if filter.Semester != nil {
		conditions = append(conditions, fmt.Sprintf("semester = $%d", idx))
		args = append(args, *filter.Semester)
		idx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var totalItems int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM blok %s", whereClause)
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&totalItems); err != nil {
		return domain.PaginatedResult[domain.Blok]{}, fmt.Errorf("blokRepo.List count: %w", err)
	}

	offset := (filter.Page - 1) * filter.Limit
	queryArgs := append(append([]any{}, args...), filter.Limit, offset)
	listQuery := fmt.Sprintf(`
		SELECT id, kode, nama, sks, semester, created_at, updated_at
		FROM blok
		%s
		ORDER BY semester ASC, kode ASC
		LIMIT $%d OFFSET $%d
	`, whereClause, idx, idx+1)

	rows, err := r.db.QueryContext(ctx, listQuery, queryArgs...)
	if err != nil {
		return domain.PaginatedResult[domain.Blok]{}, fmt.Errorf("blokRepo.List query: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Blok, 0)
	blokIDs := make([]uuid.UUID, 0)
	for rows.Next() {
		var b domain.Blok
		if err := rows.Scan(&b.ID, &b.Kode, &b.Nama, &b.SKS, &b.Semester, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return domain.PaginatedResult[domain.Blok]{}, fmt.Errorf("blokRepo.List scan: %w", err)
		}
		b.Komponen = make([]domain.BlokKomponen, 0)
		b.PrasyaratIDs = make([]uuid.UUID, 0)
		b.Prasyarat = make([]domain.BlokSummary, 0)
		items = append(items, b)
		blokIDs = append(blokIDs, b.ID)
	}
	if err := rows.Err(); err != nil {
		return domain.PaginatedResult[domain.Blok]{}, fmt.Errorf("blokRepo.List rows: %w", err)
	}

	if len(items) > 0 {
		if err := r.attachDetailsBatch(ctx, items, blokIDs); err != nil {
			return domain.PaginatedResult[domain.Blok]{}, err
		}
	}

	return domain.PaginatedResult[domain.Blok]{
		Items:      items,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalItems: totalItems,
		TotalPages: calcTotalPages(totalItems, filter.Limit),
	}, nil
}

func (r *blokRepo) attachDetailsBatch(ctx context.Context, items []domain.Blok, blokIDs []uuid.UUID) error {
	indexByID := make(map[uuid.UUID]int, len(items))
	for i := range items {
		indexByID[items[i].ID] = i
	}

	const kompQuery = `
		SELECT id, blok_id, nama_komponen, bobot, nilai_minimal_lulus, is_wajib, created_at
		FROM blok_komponen
		WHERE blok_id = ANY($1)
		ORDER BY nama_komponen ASC
	`
	kompRows, err := r.db.QueryContext(ctx, kompQuery, blokIDs)
	if err != nil {
		return fmt.Errorf("blokRepo.attachDetailsBatch komponen: %w", err)
	}
	defer kompRows.Close()

	for kompRows.Next() {
		var k domain.BlokKomponen
		if err := kompRows.Scan(&k.ID, &k.BlokID, &k.NamaKomponen, &k.Bobot, &k.NilaiMinimalLulus, &k.IsWajib, &k.CreatedAt); err != nil {
			return fmt.Errorf("blokRepo.attachDetailsBatch komponen scan: %w", err)
		}
		if idx, ok := indexByID[k.BlokID]; ok {
			items[idx].Komponen = append(items[idx].Komponen, k)
		}
	}
	if err := kompRows.Err(); err != nil {
		return fmt.Errorf("blokRepo.attachDetailsBatch komponen rows: %w", err)
	}

	const prasQuery = `
		SELECT bp.blok_id, p.id, p.kode, p.nama, p.sks, p.semester
		FROM blok_prasyarat bp
		JOIN blok p ON p.id = bp.prasyarat_blok_id
		WHERE bp.blok_id = ANY($1)
		ORDER BY p.kode ASC
	`
	prasRows, err := r.db.QueryContext(ctx, prasQuery, blokIDs)
	if err != nil {
		return fmt.Errorf("blokRepo.attachDetailsBatch prasyarat: %w", err)
	}
	defer prasRows.Close()

	for prasRows.Next() {
		var blokID uuid.UUID
		var ref domain.BlokSummary
		if err := prasRows.Scan(&blokID, &ref.ID, &ref.Kode, &ref.Nama, &ref.SKS, &ref.Semester); err != nil {
			return fmt.Errorf("blokRepo.attachDetailsBatch prasyarat scan: %w", err)
		}
		if idx, ok := indexByID[blokID]; ok {
			items[idx].PrasyaratIDs = append(items[idx].PrasyaratIDs, ref.ID)
			items[idx].Prasyarat = append(items[idx].Prasyarat, ref)
		}
	}
	if err := prasRows.Err(); err != nil {
		return fmt.Errorf("blokRepo.attachDetailsBatch prasyarat rows: %w", err)
	}

	return nil
}

func (r *blokRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Blok, error) {
	return r.getByIDWithQuerier(ctx, r.db, id)
}

type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func (r *blokRepo) getByIDWithQuerier(ctx context.Context, q rowQuerier, id uuid.UUID) (*domain.Blok, error) {
	const query = `
		SELECT id, kode, nama, sks, semester, created_at, updated_at
		FROM blok
		WHERE id = $1
	`
	var b domain.Blok
	err := q.QueryRowContext(ctx, query, id).Scan(&b.ID, &b.Kode, &b.Nama, &b.SKS, &b.Semester, &b.CreatedAt, &b.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("blokRepo.GetByID: blok tidak ditemukan: %w", domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("blokRepo.GetByID: %w", err)
	}

	b.Komponen = make([]domain.BlokKomponen, 0)
	b.PrasyaratIDs = make([]uuid.UUID, 0)
	b.Prasyarat = make([]domain.BlokSummary, 0)

	kompRows, err := q.QueryContext(ctx, `
		SELECT id, blok_id, nama_komponen, bobot, nilai_minimal_lulus, is_wajib, created_at
		FROM blok_komponen
		WHERE blok_id = $1
		ORDER BY nama_komponen ASC
	`, id)
	if err != nil {
		return nil, fmt.Errorf("blokRepo.GetByID komponen: %w", err)
	}
	defer kompRows.Close()

	for kompRows.Next() {
		var k domain.BlokKomponen
		if err := kompRows.Scan(&k.ID, &k.BlokID, &k.NamaKomponen, &k.Bobot, &k.NilaiMinimalLulus, &k.IsWajib, &k.CreatedAt); err != nil {
			return nil, fmt.Errorf("blokRepo.GetByID komponen scan: %w", err)
		}
		b.Komponen = append(b.Komponen, k)
	}
	if err := kompRows.Err(); err != nil {
		return nil, fmt.Errorf("blokRepo.GetByID komponen rows: %w", err)
	}

	prasRows, err := q.QueryContext(ctx, `
		SELECT p.id, p.kode, p.nama, p.sks, p.semester
		FROM blok_prasyarat bp
		JOIN blok p ON p.id = bp.prasyarat_blok_id
		WHERE bp.blok_id = $1
		ORDER BY p.kode ASC
	`, id)
	if err != nil {
		return nil, fmt.Errorf("blokRepo.GetByID prasyarat: %w", err)
	}
	defer prasRows.Close()

	for prasRows.Next() {
		var ref domain.BlokSummary
		if err := prasRows.Scan(&ref.ID, &ref.Kode, &ref.Nama, &ref.SKS, &ref.Semester); err != nil {
			return nil, fmt.Errorf("blokRepo.GetByID prasyarat scan: %w", err)
		}
		b.PrasyaratIDs = append(b.PrasyaratIDs, ref.ID)
		b.Prasyarat = append(b.Prasyarat, ref)
	}
	if err := prasRows.Err(); err != nil {
		return nil, fmt.Errorf("blokRepo.GetByID prasyarat rows: %w", err)
	}

	return &b, nil
}

func (r *blokRepo) ExistsAll(ctx context.Context, ids []uuid.UUID) (bool, error) {
	if len(ids) == 0 {
		return true, nil
	}
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM blok WHERE id = ANY($1)`, ids).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("blokRepo.ExistsAll: %w", err)
	}
	return count == len(ids), nil
}

func (r *blokRepo) GetPrerequisiteGraph(ctx context.Context) (map[uuid.UUID][]uuid.UUID, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT blok_id, prasyarat_blok_id FROM blok_prasyarat`)
	if err != nil {
		return nil, fmt.Errorf("blokRepo.GetPrerequisiteGraph: %w", err)
	}
	defer rows.Close()

	graph := make(map[uuid.UUID][]uuid.UUID)
	for rows.Next() {
		var blokID, prereqID uuid.UUID
		if err := rows.Scan(&blokID, &prereqID); err != nil {
			return nil, fmt.Errorf("blokRepo.GetPrerequisiteGraph scan: %w", err)
		}
		graph[blokID] = append(graph[blokID], prereqID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("blokRepo.GetPrerequisiteGraph rows: %w", err)
	}
	return graph, nil
}

func (r *blokRepo) CreateWithDetails(ctx context.Context, blok domain.Blok, komponen []domain.BlokKomponen, prasyaratIDs []uuid.UUID) (*domain.Blok, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("blokRepo.CreateWithDetails begin tx: %w", err)
	}
	defer tx.Rollback()

	var createdID uuid.UUID
	err = tx.QueryRowContext(ctx, `
		INSERT INTO blok (kode, nama, sks, semester)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, blok.Kode, blok.Nama, blok.SKS, blok.Semester).Scan(&createdID)
	if err != nil {
		return nil, mapPGError("blokRepo.CreateWithDetails insert blok", err)
	}

	for _, k := range komponen {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO blok_komponen (blok_id, nama_komponen, bobot, nilai_minimal_lulus, is_wajib)
			VALUES ($1, $2, $3, $4, $5)
		`, createdID, k.NamaKomponen, k.Bobot, k.NilaiMinimalLulus, k.IsWajib); err != nil {
			return nil, mapPGError("blokRepo.CreateWithDetails insert komponen", err)
		}
	}

	for _, prereqID := range prasyaratIDs {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO blok_prasyarat (blok_id, prasyarat_blok_id)
			VALUES ($1, $2)
		`, createdID, prereqID); err != nil {
			return nil, mapPGError("blokRepo.CreateWithDetails insert prasyarat", err)
		}
	}

	created, err := r.getByIDWithQuerier(ctx, tx, createdID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("blokRepo.CreateWithDetails commit: %w", err)
	}
	return created, nil
}

func (r *blokRepo) UpdateWithDetails(ctx context.Context, id uuid.UUID, blok domain.Blok, komponen []domain.BlokKomponen, prasyaratIDs []uuid.UUID) (*domain.Blok, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("blokRepo.UpdateWithDetails begin tx: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		UPDATE blok
		SET kode = $2, nama = $3, sks = $4, semester = $5, updated_at = now()
		WHERE id = $1
	`, id, blok.Kode, blok.Nama, blok.SKS, blok.Semester)
	if err != nil {
		return nil, mapPGError("blokRepo.UpdateWithDetails update blok", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("blokRepo.UpdateWithDetails rows affected: %w", err)
	}
	if affected == 0 {
		return nil, fmt.Errorf("blokRepo.UpdateWithDetails: blok tidak ditemukan: %w", domain.ErrNotFound)
	}

	// Upsert komponen by (blok_id, nama_komponen) and remove components not in the new list.
	keepNames := make([]string, 0, len(komponen))
	for _, k := range komponen {
		keepNames = append(keepNames, string(k.NamaKomponen))
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO blok_komponen (blok_id, nama_komponen, bobot, nilai_minimal_lulus, is_wajib)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (blok_id, nama_komponen) DO UPDATE SET
				bobot = EXCLUDED.bobot,
				nilai_minimal_lulus = EXCLUDED.nilai_minimal_lulus,
				is_wajib = EXCLUDED.is_wajib
		`, id, k.NamaKomponen, k.Bobot, k.NilaiMinimalLulus, k.IsWajib); err != nil {
			return nil, mapPGError("blokRepo.UpdateWithDetails upsert komponen", err)
		}
	}

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM blok_komponen
		WHERE blok_id = $1 AND NOT (nama_komponen::text = ANY($2))
	`, id, keepNames); err != nil {
		return nil, mapPGError("blokRepo.UpdateWithDetails delete removed komponen", err)
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM blok_prasyarat WHERE blok_id = $1`, id); err != nil {
		return nil, mapPGError("blokRepo.UpdateWithDetails clear prasyarat", err)
	}
	for _, prereqID := range prasyaratIDs {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO blok_prasyarat (blok_id, prasyarat_blok_id)
			VALUES ($1, $2)
		`, id, prereqID); err != nil {
			return nil, mapPGError("blokRepo.UpdateWithDetails insert prasyarat", err)
		}
	}

	updated, err := r.getByIDWithQuerier(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("blokRepo.UpdateWithDetails commit: %w", err)
	}
	return updated, nil
}

func (r *blokRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM blok WHERE id = $1`, id)
	if err != nil {
		return mapPGError("blokRepo.Delete", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("blokRepo.Delete rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("blokRepo.Delete: blok tidak ditemukan: %w", domain.ErrNotFound)
	}
	return nil
}
