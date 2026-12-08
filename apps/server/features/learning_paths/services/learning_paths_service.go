// Package services holds the business rules of the learning_paths feature.
package services

import (
	"context"
	"errors"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/learning_paths/repositories"
)

// ErrUnauthorized means the context carries no user id.
var ErrUnauthorized = errors.New("unauthorized")

// Errors returned by the service methods, besides ErrUnauthorized.
var (
	// ErrInvalidSkill means the target skill id is not a positive number.
	ErrInvalidSkill = errors.New("invalid target skill")
	// ErrSkillNotFound means the target skill does not exist.
	ErrSkillNotFound = repositories.ErrSkillNotFound
	// ErrTargetNoLanguage means the target skill has no programming language.
	ErrTargetNoLanguage = errors.New("target skill has no language")
	// ErrPathNotFound means the path is missing or not the caller's.
	ErrPathNotFound = repositories.ErrPathNotFound
	// ErrTaskNotFound means the task is missing, not in the path, or the path
	// is not the caller's.
	ErrTaskNotFound = repositories.ErrTaskNotFound
	// ErrNothingToLearn means the gap is empty or no concept has a seeded task.
	ErrNothingToLearn = errors.New("nothing to learn")
	// ErrInvalidID means a path or task id is not a positive number.
	ErrInvalidID = errors.New("invalid id")
	// ErrInvalidTimezone means the time zone is not a known IANA name.
	ErrInvalidTimezone = errors.New("invalid time zone")
)

// GapSource supplies the concepts a user still has to learn for a target
// skill, from the skill gap analysis. The learning_paths feature does not
// import skill_gap; app wires an adapter. Implementations return
// ErrSkillNotFound or ErrTargetNoLanguage for those cases.
type GapSource interface {
	MissingConceptIDs(ctx context.Context, targetSkillID int64) ([]int64, error)
	// Analyze returns the full analysis, with the same errors.
	Analyze(ctx context.Context, targetSkillID int64) (GapAnalysis, error)
}

// Service implements the rules for the signed-in user's learning paths. The
// user is always taken from the request context.
type Service struct {
	repo repositories.Repository
	gap  GapSource
	now  func() time.Time
}

// New returns a Service backed by repo. gap supplies the skill gap.
func New(repo repositories.Repository, gap GapSource) *Service {
	return &Service{repo: repo, gap: gap, now: time.Now}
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
