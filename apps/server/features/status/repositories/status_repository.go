// Package repositories provides data access for the status feature.
package repositories

import "context"

// StatusRepository is the data-access boundary for the status feature.
// A future database-backed implementation can satisfy this interface
// without changing the StatusService.
type StatusRepository interface {
	GetStatus(ctx context.Context) (string, error)
}

// InMemoryStatusRepository always reports "ok" and imports no database driver.
type InMemoryStatusRepository struct{}

// NewInMemoryStatusRepository returns an InMemoryStatusRepository.
func NewInMemoryStatusRepository() *InMemoryStatusRepository {
	return &InMemoryStatusRepository{}
}

// GetStatus returns "ok" and a nil error.
func (r *InMemoryStatusRepository) GetStatus(ctx context.Context) (string, error) {
	return "ok", nil
}

var _ StatusRepository = (*InMemoryStatusRepository)(nil)
