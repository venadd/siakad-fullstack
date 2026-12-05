package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/middleware"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo            domain.AuthRepository
	jwtSecret       string
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

func NewAuthService(repo domain.AuthRepository, jwtSecret string, accessTTL, refreshTTL time.Duration) *AuthService {
	return &AuthService{
		repo:            repo,
		jwtSecret:       jwtSecret,
		accessTokenTTL:  accessTTL,
		refreshTokenTTL: refreshTTL,
	}
}

func (s *AuthService) Login(ctx context.Context, input domain.LoginInput) (*domain.AuthTokenPair, error) {
	email := strings.TrimSpace(strings.ToLower(input.Email))
	if email == "" || input.Password == "" {
		return nil, fmt.Errorf("email dan password wajib diisi: %w", domain.ErrBadRequest)
	}

	user, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("email atau password salah: %w", domain.ErrUnauthorized)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, fmt.Errorf("email atau password salah: %w", domain.ErrUnauthorized)
	}

	profile, err := s.repo.GetUserProfileByID(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	rawRefresh, refreshHash, err := generateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("authService.Login generate refresh token: %w", err)
	}

	if err := s.repo.StoreRefreshToken(ctx, user.ID, refreshHash, time.Now().Add(s.refreshTokenTTL)); err != nil {
		return nil, err
	}

	accessToken, err := s.signAccessToken(*profile)
	if err != nil {
		return nil, fmt.Errorf("authService.Login sign access token: %w", err)
	}

	return &domain.AuthTokenPair{
		AccessToken:      accessToken,
		RefreshToken:     rawRefresh,
		ExpiresInSeconds: int64(s.accessTokenTTL.Seconds()),
		User:             *profile,
	}, nil
}

func (s *AuthService) Refresh(ctx context.Context, rawRefreshToken string) (*domain.AuthTokenPair, error) {
	trimmed := strings.TrimSpace(rawRefreshToken)
	if trimmed == "" {
		return nil, fmt.Errorf("refresh_token wajib diisi: %w", domain.ErrBadRequest)
	}

	oldHash := hashTokenSHA256(trimmed)
	newRaw, newHash, err := generateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("authService.Refresh generate token: %w", err)
	}

	profile, err := s.repo.RotateRefreshToken(ctx, oldHash, newHash, time.Now().Add(s.refreshTokenTTL))
	if err != nil {
		return nil, err
	}

	accessToken, err := s.signAccessToken(*profile)
	if err != nil {
		return nil, fmt.Errorf("authService.Refresh sign access token: %w", err)
	}

	return &domain.AuthTokenPair{
		AccessToken:      accessToken,
		RefreshToken:     newRaw,
		ExpiresInSeconds: int64(s.accessTokenTTL.Seconds()),
		User:             *profile,
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, rawRefreshToken string) error {
	trimmed := strings.TrimSpace(rawRefreshToken)
	if trimmed == "" {
		return fmt.Errorf("refresh_token wajib diisi: %w", domain.ErrBadRequest)
	}
	return s.repo.RevokeRefreshToken(ctx, hashTokenSHA256(trimmed))
}

func (s *AuthService) Me(ctx context.Context, userID uuid.UUID) (*domain.AuthUserProfile, error) {
	return s.repo.GetUserProfileByID(ctx, userID)
}

func (s *AuthService) signAccessToken(profile domain.AuthUserProfile) (string, error) {
	now := time.Now()
	claims := middleware.Claims{
		UserID:      profile.ID,
		Role:        profile.Role,
		MahasiswaID: profile.MahasiswaID,
		DosenID:     profile.DosenID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   profile.ID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTokenTTL)),
		},
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("sign JWT: %w", err)
	}
	return signed, nil
}

func generateRefreshToken() (raw string, hash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("rand.Read: %w", err)
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	hash = hashTokenSHA256(raw)
	return raw, hash, nil
}

func hashTokenSHA256(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
