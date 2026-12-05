package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/middleware"
)

func TestRoleAndOwnershipEnforcement(t *testing.T) {
	mhsSelf := uuid.New()
	mhsOther := uuid.New()

	tests := []struct {
		name       string
		actor      middleware.Actor
		allowed    []domain.UserRole
		wantStatus int
	}{
		{
			name:       "mahasiswa ditolak mengakses route khusus admin",
			actor:      middleware.Actor{UserID: uuid.New(), Role: domain.RoleMahasiswa, MahasiswaID: &mhsSelf},
			allowed:    []domain.UserRole{domain.RoleAdminAkademik},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "dosen ditolak mengakses route KRS mahasiswa",
			actor:      middleware.Actor{UserID: uuid.New(), Role: domain.RoleDosen},
			allowed:    []domain.UserRole{domain.RoleMahasiswa, domain.RoleAdminAkademik},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "admin_akademik diizinkan mengakses route admin",
			actor:      middleware.Actor{UserID: uuid.New(), Role: domain.RoleAdminAkademik},
			allowed:    []domain.UserRole{domain.RoleAdminAkademik},
			wantStatus: http.StatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			})
			h := middleware.RequireRoles(tc.allowed...)(next)

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req = req.WithContext(context.WithValue(req.Context(), middleware.ActorContextKey, tc.actor))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d", tc.wantStatus, rec.Code)
			}
		})
	}

	t.Run("mahasiswa ditolak melihat KRS mahasiswa lain", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/krs?mahasiswa_id="+mhsOther.String(), nil)
		actor := middleware.Actor{UserID: uuid.New(), Role: domain.RoleMahasiswa, MahasiswaID: &mhsSelf}
		req = req.WithContext(context.WithValue(req.Context(), middleware.ActorContextKey, actor))

		_, _, _, err := resolveKrsQueryTarget(req)
		if err == nil {
			t.Fatal("expected forbidden error when querying another student's KRS")
		}
	})
}
