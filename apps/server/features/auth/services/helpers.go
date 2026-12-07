package services

import (
	"context"
	"crypto/rand"
	"fmt"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/token"
)

// newUUID returns a random (version 4) UUID in canonical text form.
func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate uuid: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// newFamilyID returns a new refresh token family id.
func newFamilyID() (string, error) { return newUUID() }

// issueTokens creates an access token and a new refresh token in familyID and
// stores the refresh token hash through repo (pass the transaction-bound
// repository inside WithTx). An empty familyID starts a new family.
func (s *AuthService) issueTokens(ctx context.Context, repo repositories.TokenRepository, user repositories.User, familyID string) (AuthResult, error) {
	if familyID == "" {
		id, err := newFamilyID()
		if err != nil {
			return AuthResult{}, err
		}
		familyID = id
	}
	access, accessExp, err := s.tokens.IssueAccessToken(user.ID)
	if err != nil {
		return AuthResult{}, fmt.Errorf("issue access token: %w", err)
	}
	raw, hash, err := token.NewOpaque()
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate refresh token: %w", err)
	}
	refreshExp := s.clock().Add(s.cfg.RefreshTokenTTL)
	if _, err := repo.CreateRefreshToken(ctx, repositories.NewRefreshToken{
		UserID:    user.ID,
		FamilyID:  familyID,
		TokenHash: hash,
		ExpiresAt: refreshExp,
	}); err != nil {
		return AuthResult{}, fmt.Errorf("store refresh token: %w", err)
	}
	return AuthResult{
		User:                  user,
		AccessToken:           access,
		AccessTokenExpiresAt:  accessExp,
		RefreshToken:          raw,
		RefreshTokenExpiresAt: refreshExp,
	}, nil
}
