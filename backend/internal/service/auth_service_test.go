package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type fakeAuthRepo struct {
	user          *domain.User
	profile       *domain.AuthUserProfile
	storedHash    string
	rotateErr     error
	revokedCalled bool
}

func (f *fakeAuthRepo) FindUserByEmail(_ context.Context, email string) (*domain.User, error) {
	if f.user != nil && f.user.Email == email {
		return f.user, nil
	}
	return nil, domain.ErrUnauthorized
}
func (f *fakeAuthRepo) GetUserProfileByID(_ context.Context, _ uuid.UUID) (*domain.AuthUserProfile, error) {
	return f.profile, nil
}
func (f *fakeAuthRepo) StoreRefreshToken(_ context.Context, _ uuid.UUID, tokenHash string, _ time.Time) error {
	f.storedHash = tokenHash
	return nil
}
func (f *fakeAuthRepo) RotateRefreshToken(_ context.Context, oldHash, newHash string, _ time.Time) (*domain.AuthUserProfile, error) {
	if f.rotateErr != nil {
		return nil, f.rotateErr
	}
	if oldHash != f.storedHash {
		return nil, domain.ErrUnauthorized
	}
	f.storedHash = newHash
	return f.profile, nil
}
func (f *fakeAuthRepo) RevokeRefreshToken(_ context.Context, _ string) error {
	f.revokedCalled = true
	return nil
}

func TestAuthService_LoginRefreshLogout(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("Password123!"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	uid := uuid.New()
	mhsID := uuid.New()

	repo := &fakeAuthRepo{
		user: &domain.User{
			ID:           uid,
			Email:        "mhs@fk.dinus.ac.id",
			PasswordHash: string(hash),
			Role:         domain.RoleMahasiswa,
		},
		profile: &domain.AuthUserProfile{
			ID:          uid,
			Email:       "mhs@fk.dinus.ac.id",
			Role:        domain.RoleMahasiswa,
			MahasiswaID: &mhsID,
			Nama:        "Nadia",
		},
	}

	svc := NewAuthService(repo, "test-secret-key-min-32-characters", 15*time.Minute, 7*24*time.Hour)

	t.Run("login gagal password salah", func(t *testing.T) {
		_, err := svc.Login(context.Background(), domain.LoginInput{
			Email:    "mhs@fk.dinus.ac.id",
			Password: "wrong",
		})
		if !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("expected ErrUnauthorized, got %v", err)
		}
	})

	t.Run("login sukses menyimpan hash SHA-256 bukan plaintext", func(t *testing.T) {
		pair, err := svc.Login(context.Background(), domain.LoginInput{
			Email:    "mhs@fk.dinus.ac.id",
			Password: "Password123!",
		})
		if err != nil {
			t.Fatalf("unexpected login error: %v", err)
		}
		if pair.AccessToken == "" || pair.RefreshToken == "" {
			t.Fatal("expected non-empty tokens")
		}
		if repo.storedHash == pair.RefreshToken {
			t.Fatal("refresh token must be stored hashed, not plaintext")
		}
		if repo.storedHash != hashTokenSHA256(pair.RefreshToken) {
			t.Fatal("stored refresh token hash must match SHA-256")
		}

		rotated, err := svc.Refresh(context.Background(), pair.RefreshToken)
		if err != nil {
			t.Fatalf("unexpected refresh error: %v", err)
		}
		if rotated.RefreshToken == pair.RefreshToken {
			t.Fatal("refresh token must rotate on refresh")
		}

		// Reusing old refresh token must fail
		if _, err := svc.Refresh(context.Background(), pair.RefreshToken); !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("expected ErrUnauthorized on reused refresh token, got %v", err)
		}

		if err := svc.Logout(context.Background(), rotated.RefreshToken); err != nil {
			t.Fatalf("unexpected logout error: %v", err)
		}
		if !repo.revokedCalled {
			t.Fatal("expected RevokeRefreshToken to be called")
		}
	})
}
