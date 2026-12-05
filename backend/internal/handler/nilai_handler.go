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

type NilaiHandler struct {
	svc *service.NilaiService
}

func NewNilaiHandler(svc *service.NilaiService) *NilaiHandler {
	return &NilaiHandler{svc: svc}
}

func (h *NilaiHandler) GetPeserta(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.GetActor(r.Context())
	if !ok {
		WriteError(w, fmt.Errorf("unauthorized: %w", domain.ErrUnauthorized))
		return
	}

	blokID, err := parseUUIDParam(r, "blokId")
	if err != nil {
		WriteError(w, err)
		return
	}

	rawTA := strings.TrimSpace(r.URL.Query().Get("tahun_akademik_id"))
	if rawTA == "" {
		WriteError(w, fmt.Errorf("parameter query tahun_akademik_id wajib diisi: %w", domain.ErrBadRequest))
		return
	}
	taID, err := uuid.Parse(rawTA)
	if err != nil {
		WriteError(w, fmt.Errorf("tahun_akademik_id tidak valid: %w", domain.ErrBadRequest))
		return
	}

	res, err := h.svc.GetPeserta(r.Context(), actor, blokID, taID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, res)
}

func (h *NilaiHandler) Upsert(w http.ResponseWriter, r *http.Request) {
	h.handleUpsert(w, r, "", false)
}

func (h *NilaiHandler) InputRemedial(w http.ResponseWriter, r *http.Request) {
	h.handleUpsert(w, r, "remedial", false)
}

func (h *NilaiHandler) AdminOverride(w http.ResponseWriter, r *http.Request) {
	h.handleUpsert(w, r, "", true)
}

func (h *NilaiHandler) handleUpsert(w http.ResponseWriter, r *http.Request, forcedTipe string, isOverride bool) {
	actor, ok := middleware.GetActor(r.Context())
	if !ok {
		WriteError(w, fmt.Errorf("unauthorized: %w", domain.ErrUnauthorized))
		return
	}

	krsBlokID, err := parseUUIDParam(r, "krsBlokId")
	if err != nil {
		WriteError(w, err)
		return
	}

	var input domain.InputNilaiRequest
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}
	if forcedTipe != "" {
		input.Tipe = forcedTipe
	}

	updated, err := h.svc.InputOrUpdateNilai(r.Context(), actor, krsBlokID, input, isOverride)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, updated)
}

func (h *NilaiHandler) Lock(w http.ResponseWriter, r *http.Request) {
	krsBlokID, err := parseUUIDParam(r, "krsBlokId")
	if err != nil {
		WriteError(w, err)
		return
	}

	var input domain.LockNilaiRequest
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}

	locked, err := h.svc.LockNilai(r.Context(), krsBlokID, input.Version)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, locked)
}

func (h *NilaiHandler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.GetActor(r.Context())
	if !ok {
		WriteError(w, fmt.Errorf("unauthorized: %w", domain.ErrUnauthorized))
		return
	}

	krsBlokID, err := parseUUIDParam(r, "krsBlokId")
	if err != nil {
		WriteError(w, err)
		return
	}

	logs, err := h.svc.ListAuditLogs(r.Context(), actor, krsBlokID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, logs)
}
