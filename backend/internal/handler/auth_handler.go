package handler

import (
	"fmt"
	"net/http"

	"github.com/venadd/siakad-fullstack/backend/internal/domain"
	"github.com/venadd/siakad-fullstack/backend/internal/middleware"
	"github.com/venadd/siakad-fullstack/backend/internal/service"
)

type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input domain.LoginInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}

	pair, err := h.svc.Login(r.Context(), input)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, pair)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var input domain.RefreshInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}

	pair, err := h.svc.Refresh(r.Context(), input.RefreshToken)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, pair)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var input domain.RefreshInput
	if err := DecodeJSON(r, &input); err != nil {
		WriteError(w, err)
		return
	}

	if err := h.svc.Logout(r.Context(), input.RefreshToken); err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{"message": "logout berhasil"})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	actor, ok := middleware.GetActor(r.Context())
	if !ok {
		WriteError(w, fmt.Errorf("unauthorized: %w", domain.ErrUnauthorized))
		return
	}

	profile, err := h.svc.Me(r.Context(), actor.UserID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, profile)
}
