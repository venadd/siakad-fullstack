package repository

import (
	"context"
	"fmt"
	"strings"

	"database/sql"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type blokDosenRepo struct {
	db *sql.DB
}

func NewBlokDosenRepository(db *sql.DB) domain.BlokDosenRepository {
	return &blokDosenRepo{db: db}
}

func (r *blokDosenRepo) Assign(ctx context.Context, blokID, dosenID, tahunAkademikID uuid.UUID) error {
	const query = `
		INSERT INTO blok_dosen (blok_id, dosen_id, tahun_akademik_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (blok_id, dosen_id, tahun_akademik_id) DO NOTHING
	`
	if _, err := r.db.ExecContext(ctx, query, blokID, dosenID, tahunAkademikID); err != nil {
		return mapPGError("blokDosenRepo.Assign", err)
	}
	return nil
}

func (r *blokDosenRepo) ListByDosen(ctx context.Context, dosenID *uuid.UUID, tahunAkademikID *uuid.UUID) ([]domain.BlokDosenAssignment, error) {
	conditions := make([]string, 0, 2)
	args := make([]any, 0, 2)
	idx := 1

	if dosenID != nil {
		conditions = append(conditions, fmt.Sprintf("bd.dosen_id = $%d", idx))
		args = append(args, *dosenID)
		idx++
	}
	if tahunAkademikID != nil {
		conditions = append(conditions, fmt.Sprintf("bd.tahun_akademik_id = $%d", idx))
		args = append(args, *tahunAkademikID)
		idx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	query := fmt.Sprintf(`
		SELECT
			bd.blok_id, b.kode, b.nama, b.sks, b.semester,
			bd.dosen_id, d.nama,
			bd.tahun_akademik_id, ta.kode
		FROM blok_dosen bd
		JOIN blok b ON b.id = bd.blok_id
		JOIN dosen d ON d.id = bd.dosen_id
		JOIN tahun_akademik ta ON ta.id = bd.tahun_akademik_id
		%s
		ORDER BY ta.tahun_mulai DESC, b.semester ASC, b.kode ASC
	`, whereClause)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("blokDosenRepo.ListByDosen query: %w", err)
	}
	defer rows.Close()

	items := make([]domain.BlokDosenAssignment, 0)
	for rows.Next() {
		var a domain.BlokDosenAssignment
		if err := rows.Scan(
			&a.BlokID, &a.BlokKode, &a.BlokNama, &a.SKS, &a.Semester,
			&a.DosenID, &a.DosenNama,
			&a.TahunAkademikID, &a.TahunAkademikKode,
		); err != nil {
			return nil, fmt.Errorf("blokDosenRepo.ListByDosen scan: %w", err)
		}
		items = append(items, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("blokDosenRepo.ListByDosen rows: %w", err)
	}
	return items, nil
}

func (r *blokDosenRepo) IsDosenAssigned(ctx context.Context, dosenID, blokID, tahunAkademikID uuid.UUID) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1 FROM blok_dosen
			WHERE dosen_id = $1 AND blok_id = $2 AND tahun_akademik_id = $3
		)
	`
	var exists bool
	if err := r.db.QueryRowContext(ctx, query, dosenID, blokID, tahunAkademikID).Scan(&exists); err != nil {
		return false, fmt.Errorf("blokDosenRepo.IsDosenAssigned: %w", err)
	}
	return exists, nil
}
