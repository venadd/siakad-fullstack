package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/middleware"
	"github.com/venadd/siakad-fullstack/backend/internal/service"
)

type MahasiswaHandler struct {
	svc *service.MahasiswaService
}

func NewMahasiswaHandler(svc *service.MahasiswaService) *MahasiswaHandler {
	return &MahasiswaHandler{svc: svc}
}

func (h *MahasiswaHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, search, err := parsePagination(r)
	if err != nil {
		WriteError(w, err)
		return
	}

	angkatan, err := parseOptionalInt(r, "angkatan")
	if err != nil {
		WriteError(w, err)
		return
	}

	status := strings.TrimSpace(r.URL.Query().Get("status"))
	res, err := h.svc.List(r.Context(), domain.MahasiswaFilter{
		Page:     page,
		Limit:    limit,
		Search:   search,
		Status:   status,
		Angkatan: angkatan,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, res)
}

func (h *MahasiswaHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	if actor, ok := middleware.GetActor(r.Context()); ok && actor.Role == domain.RoleMahasiswa {
		if actor.MahasiswaID == nil || *actor.MahasiswaID != id {
			WriteError(w, fmt.Errorf("mahasiswa hanya dapat mengakses profilnya sendiri: %w", domain.ErrForbidden))
			return
		}
	}

	item, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, item)
}

func (h *MahasiswaHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateMahasiswaInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}

	created, err := h.svc.Create(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, created)
}

func (h *MahasiswaHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	var input domain.UpdateMahasiswaInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}

	updated, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, updated)
}

func (h *MahasiswaHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{"message": "mahasiswa berhasil dihapus"})
}
