// Package services holds the business rules of the user_skills feature.
package services

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/user_skills/repositories"
)

// Sentinel errors returned by Service. Match them with errors.Is.
var (
	// ErrUnauthorized means the context carries no user id.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrInvalidInput means the input failed validation.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotFound means the user has no user skill with that id.
	ErrNotFound = errors.New("user skill not found")
	// ErrSkillNotFound means the referenced skill does not exist.
	ErrSkillNotFound = errors.New("skill not found")
	// ErrDuplicate means the user already holds the skill.
	ErrDuplicate = errors.New("user already has this skill")
)

// Bounds for years_of_experience.
const (
	minYears = 0
	maxYears = 80
)

var levels = map[string]struct{}{
	"beginner":     {},
	"intermediate": {},
	"advanced":     {},
	"expert":       {},
}

// AddInput is the input for Add.
type AddInput struct {
	SkillID           int64
	ProficiencyLevel  string
	YearsOfExperience *float64
}

// UpdateInput is the input for Update. It replaces both fields; a nil
// YearsOfExperience clears the value.
type UpdateInput struct {
	ProficiencyLevel  string
	YearsOfExperience *float64
}

// Service implements the rules for the signed-in user's skills. The user is
// always taken from the request context.
type Service struct {
	repo repositories.Repository
}

// New returns a Service backed by repo.
func New(repo repositories.Repository) *Service {
	return &Service{repo: repo}
}

// List returns the caller's skills.
func (s *Service) List(ctx context.Context) ([]repositories.UserSkill, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	out, err := s.repo.List(ctx, uid)
	if err != nil {
		return nil, mapErr("list user skills", err)
	}
	return out, nil
}

// Get returns one of the caller's skills.
func (s *Service) Get(ctx context.Context, id string) (repositories.UserSkill, error) {
	uid, err := userID(ctx)
	if err != nil {
		return repositories.UserSkill{}, err
	}
	if !validUUID(id) {
		return repositories.UserSkill{}, fmt.Errorf("id must be a UUID: %w", ErrInvalidInput)
	}
	out, err := s.repo.Get(ctx, uid, id)
	if err != nil {
		return repositories.UserSkill{}, mapErr("get user skill", err)
	}
	return out, nil
}

// Add gives the caller a skill.
func (s *Service) Add(ctx context.Context, in AddInput) (repositories.UserSkill, error) {
	uid, err := userID(ctx)
	if err != nil {
		return repositories.UserSkill{}, err
	}
	if in.SkillID <= 0 {
		return repositories.UserSkill{}, fmt.Errorf("skill_id must be greater than 0: %w", ErrInvalidInput)
	}
	if err := validate(in.ProficiencyLevel, in.YearsOfExperience); err != nil {
		return repositories.UserSkill{}, err
	}
	exists, err := s.repo.Exists(ctx, uid, in.SkillID)
	if err != nil {
		return repositories.UserSkill{}, mapErr("check user skill", err)
	}
	if exists {
		return repositories.UserSkill{}, ErrDuplicate
	}
	out, err := s.repo.Create(ctx, uid, repositories.NewUserSkill{
		SkillID:           in.SkillID,
		ProficiencyLevel:  in.ProficiencyLevel,
		YearsOfExperience: in.YearsOfExperience,
	})
	if err != nil {
		return repositories.UserSkill{}, mapErr("create user skill", err)
	}
	return out, nil
}

// Update replaces proficiency level and years of experience of one of the
// caller's skills.
func (s *Service) Update(ctx context.Context, id string, in UpdateInput) (repositories.UserSkill, error) {
	uid, err := userID(ctx)
	if err != nil {
		return repositories.UserSkill{}, err
	}
	if !validUUID(id) {
		return repositories.UserSkill{}, fmt.Errorf("id must be a UUID: %w", ErrInvalidInput)
	}
	if err := validate(in.ProficiencyLevel, in.YearsOfExperience); err != nil {
		return repositories.UserSkill{}, err
	}
	out, err := s.repo.Update(ctx, uid, id, repositories.UpdateUserSkill{
		ProficiencyLevel:  in.ProficiencyLevel,
		YearsOfExperience: in.YearsOfExperience,
	})
	if err != nil {
		return repositories.UserSkill{}, mapErr("update user skill", err)
	}
	return out, nil
}

// Remove deletes one of the caller's skills.
func (s *Service) Remove(ctx context.Context, id string) error {
	uid, err := userID(ctx)
	if err != nil {
		return err
	}
	if !validUUID(id) {
		return fmt.Errorf("id must be a UUID: %w", ErrInvalidInput)
	}
	if err := s.repo.Delete(ctx, uid, id); err != nil {
		return mapErr("delete user skill", err)
	}
	return nil
}

func userID(ctx context.Context) (string, error) {
	uid, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return "", ErrUnauthorized
	}
	return uid, nil
}

func validate(level string, years *float64) error {
	if _, ok := levels[level]; !ok {
		return fmt.Errorf("proficiency_level must be one of beginner, intermediate, advanced, expert: %w", ErrInvalidInput)
	}
	if years != nil {
		y := *years
		if math.IsNaN(y) || math.IsInf(y, 0) || y < minYears || y > maxYears {
			return fmt.Errorf("years_of_experience must be between %d and %d: %w", minYears, maxYears, ErrInvalidInput)
		}
	}
	return nil
}

func validUUID(s string) bool {
	var u pgtype.UUID
	return u.Scan(s) == nil
}

// mapErr translates repository sentinels to service sentinels and wraps
// anything else with op.
func mapErr(op string, err error) error {
	switch {
	case errors.Is(err, repositories.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, repositories.ErrSkillNotFound):
		return ErrSkillNotFound
	case errors.Is(err, repositories.ErrDuplicate):
		return ErrDuplicate
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}
