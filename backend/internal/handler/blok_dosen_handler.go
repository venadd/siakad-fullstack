package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/middleware"
	"github.com/venadd/siakad-fullstack/backend/internal/service"
)

type BlokDosenHandler struct {
	svc *service.BlokDosenService
}

func NewBlokDosenHandler(svc *service.BlokDosenService) *BlokDosenHandler {
	return &BlokDosenHandler{svc: svc}
}

func (h *BlokDosenHandler) Assign(w http.ResponseWriter, r *http.Request) {
	blokID, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	var input domain.AssignBlokDosenInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}

	if err := h.svc.Assign(r.Context(), blokID, input); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, map[string]string{"message": "dosen berhasil ditugaskan ke blok"})
}

func (h *BlokDosenHandler) List(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.GetActor(r.Context())
	if !ok {
		WriteError(w, fmt.Errorf("unauthorized: %w", domain.ErrUnauthorized))
		return
	}

	var dosenID *uuid.UUID
	if rawDosen := strings.TrimSpace(r.URL.Query().Get("dosen_id")); rawDosen != "" {
		parsed, err := uuid.Parse(rawDosen)
		if err != nil {
			WriteError(w, fmt.Errorf("dosen_id tidak valid: %w", domain.ErrBadRequest))
			return
		}
		dosenID = &parsed
	}

	// Enforce data ownership: dosen can only query their own block assignments.
	if actor.Role == domain.RoleDosen {
		if actor.DosenID == nil {
			WriteError(w, fmt.Errorf("akun dosen belum tertaut ke profil dosen: %w", domain.ErrForbidden))
			return
		}
		if dosenID != nil && *dosenID != *actor.DosenID {
			WriteError(w, fmt.Errorf("dosen hanya dapat melihat penugasan miliknya sendiri: %w", domain.ErrForbidden))
			return
		}
		dosenID = actor.DosenID
	}

	var taID *uuid.UUID
	if rawTA := strings.TrimSpace(r.URL.Query().Get("tahun_akademik_id")); rawTA != "" {
		parsed, err := uuid.Parse(rawTA)
		if err != nil {
			WriteError(w, fmt.Errorf("tahun_akademik_id tidak valid: %w", domain.ErrBadRequest))
			return
		}
		taID = &parsed
	}

	items, err := h.svc.List(r.Context(), dosenID, taID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, items)
}
