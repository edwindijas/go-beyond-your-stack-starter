// Package services holds the business rules of the profile feature.
package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/app/middleware"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/profile/repositories"
)

// Field limits. They match the rules in features/auth/services/validate.go,
// which are copied here because a feature must not import another feature.
const (
	maxNameLen     = 100
	minUsernameLen = 3
	maxUsernameLen = 100
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// UpdateInput holds the raw editable fields. Values are trimmed by Update.
// An empty username clears it.
type UpdateInput struct {
	FirstName string
	LastName  string
	Username  string
}

// Service implements the rules for the signed-in user's profile. The user is
// always taken from the request context.
type Service struct {
	repo repositories.Repository
}

// New returns a Service backed by repo.
func New(repo repositories.Repository) *Service {
	return &Service{repo: repo}
}

// Get returns the caller's profile.
func (s *Service) Get(ctx context.Context) (repositories.Profile, error) {
	uid, err := userID(ctx)
	if err != nil {
		return repositories.Profile{}, err
	}
	p, err := s.repo.Get(ctx, uid)
	if err != nil {
		return repositories.Profile{}, mapErr("get profile", err)
	}
	return p, nil
}

// Update validates and saves the caller's editable fields. When validation
// fails the repository is not called.
func (s *Service) Update(ctx context.Context, in UpdateInput) (repositories.Profile, error) {
	uid, err := userID(ctx)
	if err != nil {
		return repositories.Profile{}, err
	}
	first := strings.TrimSpace(in.FirstName)
	last := strings.TrimSpace(in.LastName)
	username := strings.TrimSpace(in.Username)

	var fields []FieldError
	if !validName(first) {
		fields = append(fields, FieldError{Field: "first_name", Message: "must be 1 to 100 characters"})
	}
	if !validName(last) {
		fields = append(fields, FieldError{Field: "last_name", Message: "must be 1 to 100 characters"})
	}
	if username != "" && !validUsername(username) {
		fields = append(fields, FieldError{Field: "username", Message: "must be 3 to 100 letters, digits, '_', '.' or '-'"})
	}
	if len(fields) > 0 {
		return repositories.Profile{}, &ValidationError{Fields: fields}
	}

	var uname *string
	if username != "" {
		uname = &username
	}
	p, err := s.repo.Update(ctx, uid, repositories.UpdateInput{
		FirstName: first,
		LastName:  last,
		Username:  uname,
	})
	if err != nil {
		return repositories.Profile{}, mapErr("update profile", err)
	}
	return p, nil
}

func userID(ctx context.Context) (string, error) {
	uid, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return "", ErrUnauthorized
	}
	return uid, nil
}

func validName(v string) bool {
	n := utf8.RuneCountInString(v)
	return n >= 1 && n <= maxNameLen
}

func validUsername(v string) bool {
	n := utf8.RuneCountInString(v)
	return n >= minUsernameLen && n <= maxUsernameLen && usernamePattern.MatchString(v)
}

// mapErr translates repository sentinels to service sentinels and wraps
// anything else with op.
func mapErr(op string, err error) error {
	switch {
	case errors.Is(err, repositories.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, repositories.ErrUsernameTaken):
		return ErrUsernameTaken
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}
