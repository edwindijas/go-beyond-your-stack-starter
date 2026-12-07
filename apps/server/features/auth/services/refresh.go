package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/token"
)

// Refresh exchanges a refresh token for a new access token and a new refresh
// token in the same family (rotation). The presented token is revoked.
//
// Everything runs in one transaction with the token row locked. Unknown or
// expired tokens return ErrInvalidToken. Presenting a revoked token is treated
// as reuse: the whole family is revoked and that revoke is committed (the
// transaction function returns nil), and ErrInvalidToken is returned after the
// commit. The same happens when the owner is missing or inactive.
func (s *AuthService) Refresh(ctx context.Context, rawToken string) (AuthResult, error) {
	var (
		result  AuthResult
		invalid bool
	)
	hash := token.Hash(rawToken)

	err := s.repo.WithTx(ctx, func(tx repositories.Repository) error {
		old, err := tx.GetRefreshTokenByHash(ctx, hash)
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				invalid = true
				return nil
			}
			return fmt.Errorf("get refresh token: %w", err)
		}
		if !old.ExpiresAt.After(s.clock()) {
			invalid = true
			return nil
		}
		if old.RevokedAt != nil {
			// Reuse of a rotated or revoked token: kill the whole family.
			invalid = true
			return revokeFamily(ctx, tx, old.FamilyID)
		}

		user, err := tx.GetByID(ctx, old.UserID)
		if err != nil && !errors.Is(err, repositories.ErrNotFound) {
			return fmt.Errorf("get token owner: %w", err)
		}
		if err != nil || !user.IsActive {
			invalid = true
			return revokeFamily(ctx, tx, old.FamilyID)
		}

		res, err := s.issueTokens(ctx, tx, user, old.FamilyID)
		if err != nil {
			return err
		}
		next, err := tx.GetRefreshTokenByHash(ctx, token.Hash(res.RefreshToken))
		if err != nil {
			return fmt.Errorf("get new refresh token: %w", err)
		}
		if err := tx.RotateRefreshToken(ctx, old.ID, next.ID); err != nil {
			if errors.Is(err, repositories.ErrAlreadyRevoked) {
				// Lost a race with another use of the same token. Roll back
				// so the new token is not stored.
				return repositories.ErrAlreadyRevoked
			}
			return fmt.Errorf("rotate refresh token: %w", err)
		}
		result = res
		return nil
	})
	switch {
	case errors.Is(err, repositories.ErrAlreadyRevoked):
		return AuthResult{}, ErrInvalidToken
	case err != nil:
		return AuthResult{}, err
	case invalid:
		return AuthResult{}, ErrInvalidToken
	}
	return result, nil
}

func revokeFamily(ctx context.Context, repo repositories.TokenRepository, familyID string) error {
	if err := repo.RevokeRefreshTokenFamily(ctx, familyID); err != nil {
		return fmt.Errorf("revoke token family: %w", err)
	}
	return nil
}

// SignOut revokes refresh tokens of the authenticated user. With all=true it
// revokes every token of the user. Otherwise it revokes the family of rawToken,
// but only when that token belongs to userID. Unknown or foreign tokens are
// ignored and return nil so callers cannot probe for valid tokens.
//
// Access tokens already issued stay valid until they expire (they are
// stateless); only refresh tokens are revoked.
func (s *AuthService) SignOut(ctx context.Context, userID, rawToken string, all bool) error {
	if all {
		if err := s.repo.RevokeAllUserRefreshTokens(ctx, userID); err != nil {
			return fmt.Errorf("revoke all refresh tokens: %w", err)
		}
		return nil
	}
	if rawToken == "" {
		return nil
	}
	return s.repo.WithTx(ctx, func(tx repositories.Repository) error {
		t, err := tx.GetRefreshTokenByHash(ctx, token.Hash(rawToken))
		if err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return nil
			}
			return fmt.Errorf("get refresh token: %w", err)
		}
		if t.UserID != userID {
			return nil
		}
		return revokeFamily(ctx, tx, t.FamilyID)
	})
}
