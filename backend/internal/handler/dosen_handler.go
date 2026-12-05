package handler

import (
	"net/http"

	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/service"
)

type DosenHandler struct {
	svc *service.DosenService
}

func NewDosenHandler(svc *service.DosenService) *DosenHandler {
	return &DosenHandler{svc: svc}
}

func (h *DosenHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, search, err := parsePagination(r)
	if err != nil {
		WriteError(w, err)
		return
	}

	res, err := h.svc.List(r.Context(), domain.DosenFilter{
		Page:   page,
		Limit:  limit,
		Search: search,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, res)
}

func (h *DosenHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	item, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, item)
}

func (h *DosenHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.UpsertDosenInput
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

func (h *DosenHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	var input domain.UpsertDosenInput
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

func (h *DosenHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{"message": "dosen berhasil dihapus"})
}
