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

type KrsHandler struct {
	svc *service.KrsService
}

func NewKrsHandler(svc *service.KrsService) *KrsHandler {
	return &KrsHandler{svc: svc}
}

func (h *KrsHandler) List(w http.ResponseWriter, r *http.Request) {
	mhsID, taID, semAmbil, err := resolveKrsQueryTarget(r)
	if err != nil {
		WriteError(w, err)
		return
	}

	items, err := h.svc.ListByMahasiswa(r.Context(), mhsID, taID, semAmbil)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, items)
}

func (h *KrsHandler) Overview(w http.ResponseWriter, r *http.Request) {
	mhsID, taID, semAmbil, err := resolveKrsQueryTarget(r)
	if err != nil {
		WriteError(w, err)
		return
	}

	overview, err := h.svc.GetOverview(r.Context(), mhsID, taID, semAmbil)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, overview)
}

func (h *KrsHandler) Register(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.GetActor(r.Context())
	if !ok {
		WriteError(w, fmt.Errorf("unauthorized: %w", domain.ErrUnauthorized))
		return
	}

	var input domain.RegisterKrsInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}

	if actor.Role == domain.RoleMahasiswa {
		if actor.MahasiswaID == nil {
			WriteError(w, fmt.Errorf("akun mahasiswa belum tertaut ke profil mahasiswa: %w", domain.ErrForbidden))
			return
		}
		if input.MahasiswaID != uuid.Nil && input.MahasiswaID != *actor.MahasiswaID {
			WriteError(w, fmt.Errorf("mahasiswa hanya dapat mendaftarkan KRS untuk dirinya sendiri: %w", domain.ErrForbidden))
			return
		}
		input.MahasiswaID = *actor.MahasiswaID
	}

	created, err := h.svc.Register(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, created)
}

func resolveKrsQueryTarget(r *http.Request) (uuid.UUID, *uuid.UUID, *int, error) {
	actor, ok := middleware.GetActor(r.Context())
	if !ok {
		return uuid.Nil, nil, nil, fmt.Errorf("unauthorized: %w", domain.ErrUnauthorized)
	}

	var mhsID uuid.UUID
	if rawMhs := strings.TrimSpace(r.URL.Query().Get("mahasiswa_id")); rawMhs != "" {
		parsed, err := uuid.Parse(rawMhs)
		if err != nil {
			return uuid.Nil, nil, nil, fmt.Errorf("mahasiswa_id tidak valid: %w", domain.ErrBadRequest)
		}
		mhsID = parsed
	}

	if actor.Role == domain.RoleMahasiswa {
		if actor.MahasiswaID == nil {
			return uuid.Nil, nil, nil, fmt.Errorf("akun mahasiswa belum tertaut ke profil mahasiswa: %w", domain.ErrForbidden)
		}
		if mhsID != uuid.Nil && mhsID != *actor.MahasiswaID {
			return uuid.Nil, nil, nil, fmt.Errorf("mahasiswa hanya dapat melihat KRS miliknya sendiri: %w", domain.ErrForbidden)
		}
		mhsID = *actor.MahasiswaID
	} else if mhsID == uuid.Nil {
		return uuid.Nil, nil, nil, fmt.Errorf("parameter mahasiswa_id wajib diisi: %w", domain.ErrBadRequest)
	}

	var taID *uuid.UUID
	if rawTA := strings.TrimSpace(r.URL.Query().Get("tahun_akademik_id")); rawTA != "" {
		parsed, err := uuid.Parse(rawTA)
		if err != nil {
			return uuid.Nil, nil, nil, fmt.Errorf("tahun_akademik_id tidak valid: %w", domain.ErrBadRequest)
		}
		taID = &parsed
	}

	semAmbil, err := parseOptionalInt(r, "semester_ambil")
	if err != nil {
		return uuid.Nil, nil, nil, err
	}

	return mhsID, taID, semAmbil, nil
}
