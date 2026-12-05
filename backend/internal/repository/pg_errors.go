package repository

import (
	"errors"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

func mapPGError(op string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			return fmt.Errorf("%s: data sudah terdaftar (%s): %w", op, pgErr.ConstraintName, domain.ErrConflict)
		case "23503": // foreign_key_violation
			return fmt.Errorf("%s: data masih direferensikan atau referensi tidak ditemukan: %w", op, domain.ErrConflict)
		case "23514": // check_violation
			return fmt.Errorf("%s: pelanggaran batasan nilai (%s): %w", op, pgErr.ConstraintName, domain.ErrBadRequest)
		}
	}
	return fmt.Errorf("%s: %w", op, err)
}

func calcTotalPages(totalItems, limit int) int {
	if limit <= 0 || totalItems <= 0 {
		return 0
	}
	return int(math.Ceil(float64(totalItems) / float64(limit)))
}
