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

type KoasHandler struct {
	svc *service.KoasService
}

func NewKoasHandler(svc *service.KoasService) *KoasHandler {
	return &KoasHandler{svc: svc}
}

func (h *KoasHandler) GetMaster(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.GetMasterData(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, data)
}

// --- Rumah Sakit ---

func (h *KoasHandler) ListRumahSakit(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListRumahSakit(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, list)
}

func (h *KoasHandler) CreateRumahSakit(w http.ResponseWriter, r *http.Request) {
	var input domain.UpsertRumahSakitInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}
	created, err := h.svc.CreateRumahSakit(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, created)
}

func (h *KoasHandler) UpdateRumahSakit(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}
	var input domain.UpsertRumahSakitInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}
	updated, err := h.svc.UpdateRumahSakit(r.Context(), id, input)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, updated)
}

func (h *KoasHandler) DeleteRumahSakit(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := h.svc.DeleteRumahSakit(r.Context(), id); err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "rumah sakit berhasil dihapus"})
}

// --- Departemen Klinik ---

func (h *KoasHandler) ListDepartemen(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListDepartemen(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, list)
}

func (h *KoasHandler) CreateDepartemen(w http.ResponseWriter, r *http.Request) {
	var input domain.UpsertDepartemenKlinikInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}
	created, err := h.svc.CreateDepartemen(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, created)
}

func (h *KoasHandler) UpdateDepartemen(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}
	var input domain.UpsertDepartemenKlinikInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}
	updated, err := h.svc.UpdateDepartemen(r.Context(), id, input)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, updated)
}

func (h *KoasHandler) DeleteDepartemen(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := h.svc.DeleteDepartemen(r.Context(), id); err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "departemen klinik berhasil dihapus"})
}

// --- Periode Rotasi ---

func (h *KoasHandler) ListPeriode(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListPeriode(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, list)
}

func (h *KoasHandler) CreatePeriode(w http.ResponseWriter, r *http.Request) {
	var input domain.UpsertPeriodeRotasiInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}
	created, err := h.svc.CreatePeriode(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, created)
}

func (h *KoasHandler) UpdatePeriode(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}
	var input domain.UpsertPeriodeRotasiInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}
	updated, err := h.svc.UpdatePeriode(r.Context(), id, input)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, updated)
}

func (h *KoasHandler) DeletePeriode(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := h.svc.DeletePeriode(r.Context(), id); err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "periode rotasi berhasil dihapus"})
}

// --- Kapasitas Rotasi ---

func (h *KoasHandler) ListKapasitas(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.ListKapasitas(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, list)
}

func (h *KoasHandler) UpsertKapasitas(w http.ResponseWriter, r *http.Request) {
	var input domain.UpsertKapasitasRotasiInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}
	saved, err := h.svc.UpsertKapasitas(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, saved)
}

func (h *KoasHandler) DeleteKapasitas(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := h.svc.DeleteKapasitas(r.Context(), id); err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, map[string]string{"message": "kapasitas rotasi berhasil dihapus"})
}

// --- Generate & List Jadwal Koas ---

func (h *KoasHandler) Generate(w http.ResponseWriter, r *http.Request) {
	var input domain.GenerateKoasInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}
	res, err := h.svc.GenerateJadwal(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, res)
}

func (h *KoasHandler) ListJadwal(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.GetActor(r.Context())
	if !ok {
		WriteError(w, fmt.Errorf("unauthorized: %w", domain.ErrUnauthorized))
		return
	}

	angkatan, err := parseOptionalInt(r, "angkatan")
	if err != nil {
		WriteError(w, err)
		return
	}

	var mhsID, rsID, periodeID *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("mahasiswa_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			WriteError(w, fmt.Errorf("mahasiswa_id tidak valid: %w", domain.ErrBadRequest))
			return
		}
		mhsID = &parsed
	}
	if actor.Role == domain.RoleMahasiswa {
		if actor.MahasiswaID == nil {
			WriteError(w, fmt.Errorf("akun mahasiswa belum tertaut ke profil: %w", domain.ErrForbidden))
			return
		}
		if mhsID != nil && *mhsID != *actor.MahasiswaID {
			WriteError(w, fmt.Errorf("mahasiswa hanya dapat melihat jadwal koas miliknya sendiri: %w", domain.ErrForbidden))
			return
		}
		mhsID = actor.MahasiswaID
	}

	if raw := strings.TrimSpace(r.URL.Query().Get("rumah_sakit_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			WriteError(w, fmt.Errorf("rumah_sakit_id tidak valid: %w", domain.ErrBadRequest))
			return
		}
		rsID = &parsed
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("periode_id")); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			WriteError(w, fmt.Errorf("periode_id tidak valid: %w", domain.ErrBadRequest))
			return
		}
		periodeID = &parsed
	}

	list, err := h.svc.ListJadwal(r.Context(), domain.KoasJadwalFilter{
		Angkatan:     angkatan,
		MahasiswaID:  mhsID,
		RumahSakitID: rsID,
		PeriodeID:    periodeID,
	})
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, list)
}
