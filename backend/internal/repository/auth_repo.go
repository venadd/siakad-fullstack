package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type authRepo struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) domain.AuthRepository {
	return &authRepo{db: db}
}

func (r *authRepo) FindUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	const query = `
		SELECT id, email, password_hash, role, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	var u domain.User
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("authRepo.FindUserByEmail: %w", domain.ErrUnauthorized)
	}
	if err != nil {
		return nil, fmt.Errorf("authRepo.FindUserByEmail: %w", err)
	}
	return &u, nil
}

func (r *authRepo) GetUserProfileByID(ctx context.Context, userID uuid.UUID) (*domain.AuthUserProfile, error) {
	return r.getUserProfile(ctx, r.db, userID)
}

func (r *authRepo) getUserProfile(ctx context.Context, q rowQuerier, userID uuid.UUID) (*domain.AuthUserProfile, error) {
	const query = `
		SELECT
			u.id,
			u.email,
			u.role,
			m.id AS mahasiswa_id,
			d.id AS dosen_id,
			COALESCE(m.nama, d.nama, u.email) AS nama
		FROM users u
		LEFT JOIN mahasiswa m ON m.user_id = u.id
		LEFT JOIN dosen d ON d.user_id = u.id
		WHERE u.id = $1
	`
	var p domain.AuthUserProfile
	err := q.QueryRowContext(ctx, query, userID).Scan(
		&p.ID, &p.Email, &p.Role, &p.MahasiswaID, &p.DosenID, &p.Nama,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("authRepo.getUserProfile: %w", domain.ErrUnauthorized)
	}
	if err != nil {
		return nil, fmt.Errorf("authRepo.getUserProfile: %w", err)
	}
	return &p, nil
}

func (r *authRepo) StoreRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	const query = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at, revoked)
		VALUES ($1, $2, $3, false)
	`
	if _, err := r.db.ExecContext(ctx, query, userID, tokenHash, expiresAt); err != nil {
		return fmt.Errorf("authRepo.StoreRefreshToken: %w", err)
	}
	return nil
}

func (r *authRepo) RotateRefreshToken(ctx context.Context, oldHash, newHash string, newExpiresAt time.Time) (*domain.AuthUserProfile, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("authRepo.RotateRefreshToken begin tx: %w", err)
	}
	defer tx.Rollback()

	var tokenID, userID uuid.UUID
	var expiresAt time.Time
	var revoked bool

	const selectQuery = `
		SELECT id, user_id, expires_at, revoked
		FROM refresh_tokens
		WHERE token_hash = $1
		FOR UPDATE
	`
	err = tx.QueryRowContext(ctx, selectQuery, oldHash).Scan(&tokenID, &userID, &expiresAt, &revoked)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("authRepo.RotateRefreshToken token tidak ditemukan: %w", domain.ErrUnauthorized)
	}
	if err != nil {
		return nil, fmt.Errorf("authRepo.RotateRefreshToken select: %w", err)
	}

	if revoked || !expiresAt.After(time.Now()) {
		return nil, fmt.Errorf("authRepo.RotateRefreshToken token sudah dicabut atau kedaluwarsa: %w", domain.ErrUnauthorized)
	}

	if _, err := tx.ExecContext(ctx, `UPDATE refresh_tokens SET revoked = true WHERE id = $1`, tokenID); err != nil {
		return nil, fmt.Errorf("authRepo.RotateRefreshToken revoke old: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at, revoked)
		VALUES ($1, $2, $3, false)
	`, userID, newHash, newExpiresAt); err != nil {
		return nil, fmt.Errorf("authRepo.RotateRefreshToken insert new: %w", err)
	}

	profile, err := r.getUserProfile(ctx, tx, userID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("authRepo.RotateRefreshToken commit: %w", err)
	}
	return profile, nil
}

func (r *authRepo) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	if _, err := r.db.ExecContext(ctx, `UPDATE refresh_tokens SET revoked = true WHERE token_hash = $1`, tokenHash); err != nil {
		return fmt.Errorf("authRepo.RevokeRefreshToken: %w", err)
	}
	return nil
}
