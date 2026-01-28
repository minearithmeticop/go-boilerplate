package service

import (
	"context"

	"github.com/jmoiron/sqlx"
)

// HealthService provides health check functionality
type HealthService struct {
	db *sqlx.DB
}

// NewHealthService creates a new HealthService
func NewHealthService(db *sqlx.DB) *HealthService {
	return &HealthService{
		db: db,
	}
}

// GetStatus returns the current status of the service
func (s *HealthService) GetStatus(ctx context.Context) (string, error) {
	if s.db != nil {
		if err := s.db.PingContext(ctx); err != nil {
			return "DOWN", err
		}
	}
	return "UP", nil
}
