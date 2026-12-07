package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/token"
)

// Me returns the active user with the given id. A missing or inactive user
// yields ErrUnauthorized.
func (s *AuthService) Me(ctx context.Context, userID string) (repositories.User, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if errors.Is(err, repositories.ErrNotFound) {
		return repositories.User{}, ErrUnauthorized
	}
	if err != nil {
		return repositories.User{}, fmt.Errorf("get user: %w", err)
	}
	if !user.IsActive {
		return repositories.User{}, ErrUnauthorized
	}
	return user, nil
}

// ForgotPassword starts a password reset. It returns nil for any syntactically
// valid email, whether or not an active account exists, so the response does
// not reveal registered emails. Failures after validation are logged and
// swallowed, except context cancellation.
func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	email = normalizeEmail(email)
	var f fieldErrors
	f.checkEmail("email", email)
	if err := f.err(); err != nil {
		return err
	}

	user, err := s.repo.GetByEmail(ctx, email)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil
	}
	if err != nil {
		return s.swallowRecoveryError(ctx, "look up user", "", err)
	}
	if !user.IsActive {
		return nil
	}

	raw, hash, err := token.NewOpaque()
	if err != nil {
		return s.swallowRecoveryError(ctx, "generate reset token", user.ID, err)
	}
	err = s.repo.WithTx(ctx, func(tx repositories.Repository) error {
		if err := tx.InvalidateUserPasswordResetTokens(ctx, user.ID); err != nil {
			return fmt.Errorf("invalidate reset tokens: %w", err)
		}
		if err := tx.CreatePasswordResetToken(ctx, repositories.NewResetToken{
			UserID:    user.ID,
			TokenHash: hash,
			ExpiresAt: s.clock().Add(s.cfg.ResetTokenTTL),
		}); err != nil {
			return fmt.Errorf("store reset token: %w", err)
		}
		return nil
	})
	if err != nil {
		return s.swallowRecoveryError(ctx, "store reset token", user.ID, err)
	}

	if err := s.mailer.SendPasswordReset(ctx, user.ID, user.Email, raw); err != nil {
		slog.ErrorContext(ctx, "send password reset failed",
			slog.String("user_id", user.ID),
			slog.String("error", strings.ReplaceAll(err.Error(), raw, "[redacted]")))
	}
	return nil
}

// swallowRecoveryError logs err and returns nil, unless the context is done,
// in which case it returns the error. It never logs token values.
func (s *AuthService) swallowRecoveryError(ctx context.Context, what, userID string, err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil {
		return fmt.Errorf("forgot password: %s: %w", what, err)
	}
	slog.ErrorContext(ctx, "forgot password failed",
		slog.String("step", what),
		slog.String("user_id", userID),
		slog.String("error", err.Error()))
	return nil
}

// ResetPassword sets a new password using a raw reset token and revokes every
// refresh token of the user. The password is validated first, so an invalid
// password does not consume the token.
func (s *AuthService) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	if err := validatePassword("new_password", newPassword); err != nil {
		return err
	}
	hash := token.Hash(rawToken)
	return s.repo.WithTx(ctx, func(tx repositories.Repository) error {
		rt, err := tx.GetPasswordResetTokenByHash(ctx, hash)
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrInvalidResetToken
		}
		if err != nil {
			return fmt.Errorf("get reset token: %w", err)
		}
		if rt.UsedAt != nil || !rt.ExpiresAt.After(s.clock()) {
			return ErrInvalidResetToken
		}
		used, err := tx.MarkPasswordResetTokenUsed(ctx, rt.ID)
		if err != nil {
			return fmt.Errorf("mark reset token used: %w", err)
		}
		if !used {
			return ErrInvalidResetToken
		}
		newHash, err := s.hasher.Hash(newPassword)
		if err != nil {
			return fmt.Errorf("hash password: %w", err)
		}
		if err := tx.UpdatePassword(ctx, rt.UserID, newHash); err != nil {
			return fmt.Errorf("update password: %w", err)
		}
		if err := tx.RevokeAllUserRefreshTokens(ctx, rt.UserID); err != nil {
			return fmt.Errorf("revoke refresh tokens: %w", err)
		}
		return nil
	})
}
