package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
)

// SignUpInput is the raw signup request. SignUp normalises it.
type SignUpInput struct {
	FirstName string
	LastName  string
	Username  string // optional; empty means none
	Email     string
	Password  string
}

// normalizedSignUp is the validated, normalised form of SignUpInput.
type normalizedSignUp struct {
	firstName, lastName, email string
	username                   *string
}

// normalizeSignUp trims names and username, lower-cases the email and
// validates every field. The returned error is a *ValidationError.
func normalizeSignUp(in SignUpInput) (normalizedSignUp, error) {
	n := normalizedSignUp{
		firstName: strings.TrimSpace(in.FirstName),
		lastName:  strings.TrimSpace(in.LastName),
		email:     normalizeEmail(in.Email),
	}
	var f fieldErrors
	f.checkName("first_name", n.firstName)
	f.checkName("last_name", n.lastName)
	f.checkEmail("email", n.email)
	if u := strings.TrimSpace(in.Username); u != "" {
		f.checkUsername("username", u)
		n.username = &u
	}
	f.checkPassword("password", in.Password)
	if err := f.err(); err != nil {
		return normalizedSignUp{}, err
	}
	return n, nil
}

// SignUp validates the input, creates the user and starts a new session
// (access token plus refresh token in a new family).
func (s *AuthService) SignUp(ctx context.Context, in SignUpInput) (AuthResult, error) {
	n, err := normalizeSignUp(in)
	if err != nil {
		return AuthResult{}, err
	}
	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return AuthResult{}, fmt.Errorf("hash password: %w", err)
	}
	user, err := s.repo.Create(ctx, repositories.NewUser{
		FirstName:    n.firstName,
		LastName:     n.lastName,
		Username:     n.username,
		Email:        n.email,
		PasswordHash: hash,
	})
	switch {
	case errors.Is(err, repositories.ErrEmailTaken):
		return AuthResult{}, ErrEmailTaken
	case errors.Is(err, repositories.ErrUsernameTaken):
		return AuthResult{}, ErrUsernameTaken
	case err != nil:
		return AuthResult{}, fmt.Errorf("create user: %w", err)
	}
	return s.issueTokens(ctx, s.repo, user, "")
}
