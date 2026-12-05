package service

import (
	"context"
	"database/sql"
	"fmt"
)

type HealthService struct {
	db *sql.DB
}

func NewHealthService(db *sql.DB) *HealthService {
	return &HealthService{db: db}
}

func (s *HealthService) Check(ctx context.Context) error {
	if err := s.db.PingContext(ctx); err != nil {
		return fmt.Errorf("healthService.Check ping db: %w", err)
	}
	return nil
}
