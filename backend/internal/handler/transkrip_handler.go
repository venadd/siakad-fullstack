package handler

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/middleware"
	"github.com/venadd/siakad-fullstack/backend/internal/service"
	"github.com/venadd/siakad-fullstack/backend/internal/utils"
)

type TranskripHandler struct {
	svc *service.TranskripService
}

func NewTranskripHandler(svc *service.TranskripService) *TranskripHandler {
	return &TranskripHandler{svc: svc}
}

func (h *TranskripHandler) Get(w http.ResponseWriter, r *http.Request) {
	mhsID, err := resolveTranskripTarget(r)
	if err != nil {
		WriteError(w, err)
		return
	}

	resp, err := h.svc.GetTranskrip(r.Context(), mhsID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, resp)
}

func (h *TranskripHandler) Export(w http.ResponseWriter, r *http.Request) {
	mhsID, err := resolveTranskripTarget(r)
	if err != nil {
		WriteError(w, err)
		return
	}

	format := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("format")))
	if format == "" {
		format = "pdf"
	}
	if format != "csv" && format != "pdf" {
		WriteError(w, fmt.Errorf("format ekspor harus 'csv' atau 'pdf': %w", domain.ErrBadRequest))
		return
	}

	resp, err := h.svc.GetTranskrip(r.Context(), mhsID)
	if err != nil {
		WriteError(w, err)
		return
	}

	safeNIM := strings.ReplaceAll(resp.Mahasiswa.NIM, ".", "_")
	if format == "csv" {
		data, err := utils.ExportTranskripCSV(*resp)
		if err != nil {
			WriteError(w, err)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="transkrip_%s.csv"`, safeNIM))
		w.WriteHeader(http.StatusOK)
		if _, writeErr := w.Write(data); writeErr != nil {
			log.Printf("transkripHandler.Export write csv error: %v", writeErr)
		}
		return
	}

	data, err := utils.ExportTranskripPDF(*resp)
	if err != nil {
		WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="transkrip_%s.pdf"`, safeNIM))
	w.WriteHeader(http.StatusOK)
	if _, writeErr := w.Write(data); writeErr != nil {
		log.Printf("transkripHandler.Export write pdf error: %v", writeErr)
	}
}

func resolveTranskripTarget(r *http.Request) (uuid.UUID, error) {
	actor, ok := middleware.GetActor(r.Context())
	if !ok {
		return uuid.Nil, fmt.Errorf("unauthorized: %w", domain.ErrUnauthorized)
	}

	mhsID, err := parseUUIDParam(r, "mahasiswaId")
	if err != nil {
		return uuid.Nil, err
	}

	if actor.Role == domain.RoleMahasiswa {
		if actor.MahasiswaID == nil || *actor.MahasiswaID != mhsID {
			return uuid.Nil, fmt.Errorf("mahasiswa hanya dapat mengakses transkrip miliknya sendiri: %w", domain.ErrForbidden)
		}
	}
	return mhsID, nil
}
