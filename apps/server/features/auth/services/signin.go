package services

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/crypto/bcrypt"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
)

// SignInInput is the raw signin request.
type SignInInput struct {
	Email    string
	Password string
}

// dummyHashes caches one bcrypt hash per cost, created on first use. SignIn
// verifies against it when the email is unknown, so the response time does not
// reveal whether an account exists.
var (
	dummyMu     sync.Mutex
	dummyHashes = map[int]string{}
)

// dummyHash returns the fixed dummy bcrypt hash for the configured cost.
func (s *AuthService) dummyHash() (string, error) {
	cost := s.cfg.BcryptCost
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		cost = bcrypt.DefaultCost
	}
	dummyMu.Lock()
	defer dummyMu.Unlock()
	if h, ok := dummyHashes[cost]; ok {
		return h, nil
	}
	b, err := bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), cost)
	if err != nil {
		return "", fmt.Errorf("create dummy hash: %w", err)
	}
	dummyHashes[cost] = string(b)
	return dummyHashes[cost], nil
}

// SignIn checks the credentials and starts a new session (access token plus
// refresh token in a new family). Unknown email, wrong password and inactive
// accounts all return ErrInvalidCredentials.
func (s *AuthService) SignIn(ctx context.Context, in SignInInput) (AuthResult, error) {
	email := normalizeEmail(in.Email)
	var f fieldErrors
	if email == "" {
		f.add("email", "is required")
	}
	if in.Password == "" {
		f.add("password", "is required")
	}
	if err := f.err(); err != nil {
		return AuthResult{}, err
	}

	user, err := s.repo.GetByEmail(ctx, email)
	switch {
	case errors.Is(err, repositories.ErrNotFound):
		dummy, derr := s.dummyHash()
		if derr != nil {
			return AuthResult{}, derr
		}
		s.hasher.Verify(dummy, in.Password)
		return AuthResult{}, ErrInvalidCredentials
	case err != nil:
		return AuthResult{}, fmt.Errorf("get user by email: %w", err)
	}

	if !s.hasher.Verify(user.PasswordHash, in.Password) || !user.IsActive {
		return AuthResult{}, ErrInvalidCredentials
	}

	now := s.clock()
	var res AuthResult
	err = s.repo.WithTx(ctx, func(tx repositories.Repository) error {
		if err := tx.UpdateLastLogin(ctx, user.ID, now); err != nil {
			return fmt.Errorf("update last login: %w", err)
		}
		user.LastLoginAt = &now
		r, err := s.issueTokens(ctx, tx, user, "")
		if err != nil {
			return err
		}
		res = r
		return nil
	})
	if err != nil {
		return AuthResult{}, err
	}
	return res, nil
}
