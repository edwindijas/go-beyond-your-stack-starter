// Package services holds the business rules of the learning_paths feature.
package services

import (
	"context"
	"errors"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// ErrUnauthorized means the context carries no user id.
var ErrUnauthorized = errors.New("unauthorized")

// Service implements the rules for the signed-in user's learning paths. The
// user is always taken from the request context.
type Service struct {
	repo repositories.Repository
}

// New returns a Service backed by repo.
func New(repo repositories.Repository) *Service {
	return &Service{repo: repo}
}

// ListSkills returns the skills available for learning.
func (s *Service) ListSkills(ctx context.Context) ([]repositories.SkillRef, error) {
	if _, ok := middleware.UserIDFromContext(ctx); !ok {
		return nil, ErrUnauthorized
	}
	return s.repo.ListTutorableSkills(ctx)
}

// ListUserPaths returns the caller's learning paths.
func (s *Service) ListUserPaths(ctx context.Context) ([]repositories.UserPath, error) {
	uid, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return nil, ErrUnauthorized
	}
	return s.repo.ListUserPaths(ctx, uid)
}
