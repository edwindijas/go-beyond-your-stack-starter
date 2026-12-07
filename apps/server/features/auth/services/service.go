// Package services holds the business rules of the auth feature. AuthService
// methods live in one file each (signup.go, signin.go, ...); shared pieces
// are in this file, errors.go, validate.go and helpers.go.
package services

import (
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/mailer"
	"github.com/edwindijas/go-beyond-your-stack/apps/server/features/auth/repositories"
)

// PasswordHasher hashes and verifies passwords (satisfied by password.Hasher).
type PasswordHasher interface {
	Hash(plain string) (string, error)
	Verify(hash, plain string) bool
}

// AccessTokenIssuer issues and verifies access tokens (satisfied by *token.Issuer).
type AccessTokenIssuer interface {
	IssueAccessToken(userID string) (token string, expiresAt time.Time, err error)
	VerifyAccessToken(token string) (userID string, err error)
}

// Config holds the service settings.
type Config struct {
	RefreshTokenTTL time.Duration
	ResetTokenTTL   time.Duration
	// BcryptCost is the cost used for the dummy hash in SignIn.
	BcryptCost int
}

// AuthResult is returned by SignUp, SignIn and Refresh.
type AuthResult struct {
	User                  repositories.User
	AccessToken           string
	AccessTokenExpiresAt  time.Time
	RefreshToken          string
	RefreshTokenExpiresAt time.Time
}

// AuthService implements the auth use cases.
type AuthService struct {
	repo   repositories.Repository
	hasher PasswordHasher
	tokens AccessTokenIssuer
	mailer mailer.Mailer
	clock  func() time.Time
	cfg    Config
}

// NewAuthService builds the service. A nil clock defaults to time.Now.
func NewAuthService(
	repo repositories.Repository,
	hasher PasswordHasher,
	tokens AccessTokenIssuer,
	m mailer.Mailer,
	clock func() time.Time,
	cfg Config,
) *AuthService {
	if clock == nil {
		clock = time.Now
	}
	return &AuthService{repo: repo, hasher: hasher, tokens: tokens, mailer: m, clock: clock, cfg: cfg}
}

// VerifyAccessToken lets the service act as a middleware.TokenVerifier.
func (s *AuthService) VerifyAccessToken(tok string) (string, error) {
	return s.tokens.VerifyAccessToken(tok)
}
