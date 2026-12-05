package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/venadd/siakad-fullstack/backend/internal/domain"
)

func parsePagination(r *http.Request) (int, int, string, error) {
	q := r.URL.Query()
	page := 1
	limit := 20

	if pStr := strings.TrimSpace(q.Get("page")); pStr != "" {
		p, err := strconv.Atoi(pStr)
		if err != nil || p < 1 {
			return 0, 0, "", fmt.Errorf("parameter page harus bilangan bulat >= 1: %w", domain.ErrBadRequest)
		}
		page = p
	}

	if lStr := strings.TrimSpace(q.Get("limit")); lStr != "" {
		l, err := strconv.Atoi(lStr)
		if err != nil || l < 1 || l > 100 {
			return 0, 0, "", fmt.Errorf("parameter limit harus antara 1 dan 100: %w", domain.ErrBadRequest)
		}
		limit = l
	}

	search := strings.TrimSpace(q.Get("search"))
	return page, limit, search, nil
}

func parseUUIDParam(r *http.Request, name string) (uuid.UUID, error) {
	raw := chi.URLParam(r, name)
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, fmt.Errorf("parameter %s harus berupa UUID valid: %w", name, domain.ErrBadRequest)
	}
	return id, nil
}

func parseOptionalInt(r *http.Request, key string) (*int, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return nil, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		return nil, fmt.Errorf("parameter %s harus berupa angka: %w", key, domain.ErrBadRequest)
	}
	return &val, nil
}

func parseOptionalBool(r *http.Request, key string) (*bool, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return nil, nil
	}
	val, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, fmt.Errorf("parameter %s harus berupa boolean (true/false): %w", key, domain.ErrBadRequest)
	}
	return &val, nil
}
