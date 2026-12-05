package handler

import (
	"net/http"

	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/service"
)

type TahunAkademikHandler struct {
	svc *service.TahunAkademikService
}

func NewTahunAkademikHandler(svc *service.TahunAkademikService) *TahunAkademikHandler {
	return &TahunAkademikHandler{svc: svc}
}

func (h *TahunAkademikHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit, search, err := parsePagination(r)
	if err != nil {
		WriteError(w, err)
		return
	}

	isAktif, err := parseOptionalBool(r, "is_aktif")
	if err != nil {
		WriteError(w, err)
		return
	}

	res, err := h.svc.List(r.Context(), domain.TahunAkademikFilter{
		Page:    page,
		Limit:   limit,
		Search:  search,
		IsAktif: isAktif,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, res)
}

func (h *TahunAkademikHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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

func (h *TahunAkademikHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.UpsertTahunAkademikInput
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

func (h *TahunAkademikHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	var input domain.UpsertTahunAkademikInput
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

func (h *TahunAkademikHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{"message": "tahun akademik berhasil dihapus"})
}
