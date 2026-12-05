package handler

import (
	"net/http"

	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/service"
)

type BlokHandler struct {
	svc *service.BlokService
}

func NewBlokHandler(svc *service.BlokService) *BlokHandler {
	return &BlokHandler{svc: svc}
}

func (h *BlokHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, search, err := parsePagination(r)
	if err != nil {
		WriteError(w, err)
		return
	}

	semester, err := parseOptionalInt(r, "semester")
	if err != nil {
		WriteError(w, err)
		return
	}

	res, err := h.svc.List(r.Context(), domain.BlokFilter{
		Page:     page,
		Limit:    limit,
		Search:   search,
		Semester: semester,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, res)
}

func (h *BlokHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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

func (h *BlokHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.UpsertBlokInput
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

func (h *BlokHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	var input domain.UpsertBlokInput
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

func (h *BlokHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{"message": "blok berhasil dihapus"})
}
