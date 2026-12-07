// Package services holds the business logic between the skills controller and repository.
package services

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	apperrors "github.com/edwindijas/go-beyond-your-stack/apps/server/app/errors"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/skills/repositories"
)

// SkillView is the HTTP-independent representation of a skill.
type SkillView struct {
	ID        int64
	Name      string
	ParentID  *int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SkillsService applies skills business rules on top of a SkillsRepository.
type SkillsService struct {
	repo repositories.SkillsRepository
}

// NewSkillsService returns a SkillsService backed by repo.
func NewSkillsService(repo repositories.SkillsRepository) *SkillsService {
	return &SkillsService{repo: repo}
}

// Create trims name and creates a skill.
func (s *SkillsService) Create(ctx context.Context, name string, parentID *int64) (SkillView, error) {
	skill, err := s.repo.Create(ctx, strings.TrimSpace(name), parentID)
	if err != nil {
		return SkillView{}, mapRepoErr("create skill", err)
	}
	return toView(skill), nil
}

// Get returns the skill with the given id.
func (s *SkillsService) Get(ctx context.Context, id int64) (SkillView, error) {
	skill, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return SkillView{}, mapRepoErr("get skill", err)
	}
	return toView(skill), nil
}

// ListRoots returns all skills without a parent.
func (s *SkillsService) ListRoots(ctx context.Context) ([]SkillView, error) {
	skills, err := s.repo.ListRoots(ctx)
	if err != nil {
		return nil, mapRepoErr("list root skills", err)
	}
	return toViews(skills), nil
}

// ListAll returns every skill.
func (s *SkillsService) ListAll(ctx context.Context) ([]SkillView, error) {
	skills, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, mapRepoErr("list all skills", err)
	}
	return toViews(skills), nil
}

// ListChildren returns the direct children of parentID.
func (s *SkillsService) ListChildren(ctx context.Context, parentID int64) ([]SkillView, error) {
	if _, err := s.repo.GetByID(ctx, parentID); err != nil {
		return nil, mapRepoErr("get parent skill", err)
	}
	skills, err := s.repo.ListChildren(ctx, parentID)
	if err != nil {
		return nil, mapRepoErr("list child skills", err)
	}
	return toViews(skills), nil
}

// Update trims name and replaces the name and parent of the skill.
func (s *SkillsService) Update(ctx context.Context, id int64, name string, parentID *int64) (SkillView, error) {
	skill, err := s.repo.Update(ctx, id, strings.TrimSpace(name), parentID)
	if err != nil {
		return SkillView{}, mapRepoErr("update skill", err)
	}
	return toView(skill), nil
}

// Delete removes the skill with the given id.
func (s *SkillsService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return mapRepoErr("delete skill", err)
	}
	return nil
}

// mapRepoErr converts a repository error into an *apperrors.AppError. The
// original error is kept as the cause so errors.Is still matches it. op names
// the failed operation and is currently only used to document the call site.
func mapRepoErr(op string, err error) error {
	if err == nil {
		return nil
	}
	_ = op
	switch {
	case errors.Is(err, repositories.ErrNotFound):
		return apperrors.New(http.StatusNotFound, "Skill not found", err)
	case errors.Is(err, repositories.ErrDuplicateName):
		return apperrors.New(http.StatusConflict, "A skill with this name already exists", err)
	case errors.Is(err, repositories.ErrHasChildren):
		return apperrors.New(http.StatusConflict, "Skill has child skills", err)
	case errors.Is(err, repositories.ErrInUse):
		return apperrors.New(http.StatusConflict, "Skill is in use", err)
	case errors.Is(err, repositories.ErrParentNotFound):
		return apperrors.New(http.StatusUnprocessableEntity, "Parent skill not found", err)
	case errors.Is(err, repositories.ErrInvalidHierarchy):
		return apperrors.New(http.StatusUnprocessableEntity, "A skill cannot be its own parent", err)
	default:
		return apperrors.New(http.StatusInternalServerError, "Internal server error", err)
	}
}

func toView(s repositories.Skill) SkillView {
	return SkillView{
		ID:        s.ID,
		Name:      s.Name,
		ParentID:  s.ParentID,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}

func toViews(skills []repositories.Skill) []SkillView {
	out := make([]SkillView, 0, len(skills))
	for _, s := range skills {
		out = append(out, toView(s))
	}
	return out
}
