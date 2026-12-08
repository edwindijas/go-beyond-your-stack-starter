// Package services holds the business rules of the learning_paths feature.
package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// ErrUnauthorized means the context carries no user id.
var ErrUnauthorized = errors.New("unauthorized")

// Errors returned by GeneratePath, besides ErrUnauthorized.
var (
	// ErrInvalidSkill means the target skill id is not a positive number.
	ErrInvalidSkill = errors.New("invalid target skill")
	// ErrSkillNotFound means the target skill does not exist.
	ErrSkillNotFound = repositories.ErrSkillNotFound
	// ErrTargetNoLanguage means the target skill has no programming language.
	ErrTargetNoLanguage = errors.New("target skill has no language")
)

// GapSource supplies the concepts a user still has to learn for a target
// skill, from the skill gap analysis. The learning_paths feature does not
// import skill_gap; app wires an adapter. Implementations return
// ErrSkillNotFound or ErrTargetNoLanguage for those cases.
type GapSource interface {
	MissingConceptIDs(ctx context.Context, targetSkillID int64) ([]int64, error)
}

// Service implements the rules for the signed-in user's learning paths. The
// user is always taken from the request context.
type Service struct {
	repo repositories.Repository
	gap  GapSource
}

// New returns a Service backed by repo. gap supplies the concepts for
// GeneratePath.
func New(repo repositories.Repository, gap GapSource) *Service {
	return &Service{repo: repo, gap: gap}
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

// GeneratePath builds the caller's learning path for a target skill. It takes
// the concepts from the skill gap analysis and assigns the seeded tasks of
// those concepts, in learning order, as separate completable rows.
func (s *Service) GeneratePath(ctx context.Context, targetSkillID int64) (repositories.GeneratedPath, error) {
	uid, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return repositories.GeneratedPath{}, ErrUnauthorized
	}
	if targetSkillID <= 0 {
		return repositories.GeneratedPath{}, ErrInvalidSkill
	}
	ids, err := s.gap.MissingConceptIDs(ctx, targetSkillID)
	if err != nil {
		return repositories.GeneratedPath{}, fmt.Errorf("skill gap: %w", err)
	}
	return s.repo.CreatePathWithTasks(ctx, uid, targetSkillID, ids)
}
