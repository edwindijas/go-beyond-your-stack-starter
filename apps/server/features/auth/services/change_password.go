package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
)

// ChangePassword replaces the password of an authenticated user after
// verifying the current one. It validates the new password with the same
// policy as signup and reset, stores a new hash, revokes every refresh token
// of the user and starts a fresh session, all in one transaction. A wrong
// current password returns ErrIncorrectPassword. Passwords are never logged
// or included in errors.
func (s *AuthService) ChangePassword(ctx context.Context, userID, currentPassword, newPassword string) (AuthResult, error) {
	var f fieldErrors
	if currentPassword == "" {
		f.add("current_password", "is required")
	}
	f.checkPassword("new_password", newPassword)
	if err := f.err(); err != nil {
		return AuthResult{}, err
	}
	if currentPassword == newPassword {
		f.add("new_password", "must differ from the current password")
		return AuthResult{}, f.err()
	}
	var res AuthResult
	err := s.repo.WithTx(ctx, func(tx repositories.Repository) error {
		user, err := tx.GetByID(ctx, userID)
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrUnauthorized
		}
		if err != nil {
			return fmt.Errorf("get user: %w", err)
		}
		if !user.IsActive {
			return ErrUnauthorized
		}
		if !s.hasher.Verify(user.PasswordHash, currentPassword) {
			return ErrIncorrectPassword
		}
		newHash, err := s.hasher.Hash(newPassword)
		if err != nil {
			return fmt.Errorf("hash password: %w", err)
		}
		if err := tx.UpdatePassword(ctx, user.ID, newHash); err != nil {
			return fmt.Errorf("update password: %w", err)
		}
		if err := tx.RevokeAllUserRefreshTokens(ctx, user.ID); err != nil {
			return fmt.Errorf("revoke refresh tokens: %w", err)
		}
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
