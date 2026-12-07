// Package services holds the business rules of the user_skills feature.
package services

import (
	"context"
	"errors"
	"fmt"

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
	// ErrLocked means the user skill is locked and cannot be changed or removed.
	ErrLocked = errors.New("user skill is locked")
)

// Skill levels accepted by the service. The default applies when Add gets an
// empty level.
const (
	LevelBasic        = "basic"
	LevelIntermediate = "intermediate"
	LevelAdvanced     = "advanced"
	DefaultLevel      = LevelBasic
)

var levels = map[string]struct{}{
	LevelBasic:        {},
	LevelIntermediate: {},
	LevelAdvanced:     {},
}

// AddInput is the input for Add. An empty SkillLevel means DefaultLevel.
type AddInput struct {
	SkillID    int64
	SkillLevel string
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
	level := in.SkillLevel
	if level == "" {
		level = DefaultLevel
	}
	if err := validateLevel(level); err != nil {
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
		SkillID:    in.SkillID,
		SkillLevel: level,
	})
	if err != nil {
		return repositories.UserSkill{}, mapErr("create user skill", err)
	}
	return out, nil
}

// UpdateLevel changes the level of one of the caller's skills. It returns
// ErrLocked when the skill is locked.
func (s *Service) UpdateLevel(ctx context.Context, id, level string) (repositories.UserSkill, error) {
	uid, err := userID(ctx)
	if err != nil {
		return repositories.UserSkill{}, err
	}
	if !validUUID(id) {
		return repositories.UserSkill{}, fmt.Errorf("id must be a UUID: %w", ErrInvalidInput)
	}
	if err := validateLevel(level); err != nil {
		return repositories.UserSkill{}, err
	}
	out, err := s.repo.UpdateLevel(ctx, uid, id, level)
	if err != nil {
		return repositories.UserSkill{}, mapErr("update user skill level", err)
	}
	return out, nil
}

// Remove deletes one of the caller's skills. It returns ErrLocked when the
// skill is locked.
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

// ListAvailable returns the catalogue skills the caller does not hold.
func (s *Service) ListAvailable(ctx context.Context) ([]repositories.SkillRef, error) {
	uid, err := userID(ctx)
	if err != nil {
		return nil, err
	}
	out, err := s.repo.ListAvailable(ctx, uid)
	if err != nil {
		return nil, mapErr("list available skills", err)
	}
	return out, nil
}

func validateLevel(level string) error {
	if _, ok := levels[level]; !ok {
		return fmt.Errorf("skill_level must be one of basic, intermediate, advanced: %w", ErrInvalidInput)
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
	case errors.Is(err, repositories.ErrLocked):
		return ErrLocked
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}
