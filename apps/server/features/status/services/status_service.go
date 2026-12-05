// Package services holds the business logic of the status feature.
package services

import (
	"context"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/status/repositories"
)

// StatusService holds the status business logic. It depends on no net/http type.
type StatusService struct {
	repo repositories.StatusRepository
}

// NewStatusService receives the repository through its constructor.
func NewStatusService(repo repositories.StatusRepository) *StatusService {
	return &StatusService{repo: repo}
}

// GetStatus returns the status value obtained from the repository.
func (s *StatusService) GetStatus(ctx context.Context) (string, error) {
	return s.repo.GetStatus(ctx)
}
