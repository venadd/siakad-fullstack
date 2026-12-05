package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

type contextKey string

const ActorContextKey contextKey = "auth_actor"

type Actor struct {
	UserID      uuid.UUID
	Role        domain.UserRole
	MahasiswaID *uuid.UUID
	DosenID     *uuid.UUID
}

type Claims struct {
	UserID      uuid.UUID       `json:"user_id"`
	Role        domain.UserRole `json:"role"`
	MahasiswaID *uuid.UUID      `json:"mahasiswa_id,omitempty"`
	DosenID     *uuid.UUID      `json:"dosen_id,omitempty"`
	jwt.RegisteredClaims
}

// GetActor extracts the authenticated actor from request context.
func GetActor(ctx context.Context) (Actor, bool) {
	actor, ok := ctx.Value(ActorContextKey).(Actor)
	return actor, ok
}

// Authenticate validates the Bearer JWT and injects Actor into request context.
func Authenticate(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				w.Header().Set("Content-Type", "application/json")
				http.Error(w, `{"success":false,"error":"unauthorized: token diperlukan"}`, http.StatusUnauthorized)
				return
			}

			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			claims := &Claims{}
			token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, domain.ErrUnauthorized
				}
				return []byte(jwtSecret), nil
			})
			if err != nil || !token.Valid {
				w.Header().Set("Content-Type", "application/json")
				http.Error(w, `{"success":false,"error":"unauthorized: token tidak valid atau kedaluwarsa"}`, http.StatusUnauthorized)
				return
			}

			actor := Actor{
				UserID:      claims.UserID,
				Role:        claims.Role,
				MahasiswaID: claims.MahasiswaID,
				DosenID:     claims.DosenID,
			}
			ctx := context.WithValue(r.Context(), ActorContextKey, actor)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRoles enforces backend RBAC for allowed roles.
func RequireRoles(roles ...domain.UserRole) func(http.Handler) http.Handler {
	allowed := make(map[domain.UserRole]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := GetActor(r.Context())
			if !ok {
				w.Header().Set("Content-Type", "application/json")
				http.Error(w, `{"success":false,"error":"forbidden"}`, http.StatusForbidden)
				return
			}
			if _, exists := allowed[actor.Role]; !exists {
				w.Header().Set("Content-Type", "application/json")
				http.Error(w, `{"success":false,"error":"forbidden: role tidak memiliki akses"}`, http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
