// Package repositories defines the persistence contract of the auth feature
// (domain types, sentinel errors and the Repository interface) and its
// Postgres implementation. The service and the in-memory fake depend on this
// package, so it must not import them.
package repositories

import (
	"context"
	"errors"
	"time"
)

// Sentinel errors returned by every Repository implementation.
var (
	// ErrNotFound is returned when a row does not exist or an id is not a valid UUID.
	ErrNotFound = errors.New("not found")
	// ErrEmailTaken is returned when the email (case-insensitive) is already registered.
	ErrEmailTaken = errors.New("email already registered")
	// ErrUsernameTaken is returned when the username (case-insensitive) is already in use.
	ErrUsernameTaken = errors.New("username already taken")
	// ErrAlreadyRevoked is returned by RotateRefreshToken when the old token
	// was already revoked (or rotated), which signals a concurrent use or reuse.
	ErrAlreadyRevoked = errors.New("refresh token already revoked")
)

// User is the domain representation of a row in users.
type User struct {
	ID              string // canonical UUID text
	FirstName       string
	LastName        string
	Username        *string
	Email           string // stored lower-cased
	PasswordHash    string
	IsActive        bool
	EmailVerifiedAt *time.Time
	LastLoginAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// NewUser holds the fields needed to create a user.
type NewUser struct {
	FirstName    string
	LastName     string
	Username     *string
	Email        string
	PasswordHash string
}

// UpdateUser holds the profile fields replaced by Update. Username nil clears it.
type UpdateUser struct {
	FirstName string
	LastName  string
	Username  *string
}

// RefreshToken is the domain representation of a row in refresh_tokens.
type RefreshToken struct {
	ID         string
	UserID     string
	FamilyID   string
	TokenHash  []byte
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	ReplacedBy *string
	CreatedAt  time.Time
}

// NewRefreshToken holds the fields needed to store a refresh token.
type NewRefreshToken struct {
	UserID    string
	FamilyID  string
	TokenHash []byte
	ExpiresAt time.Time
}

// ResetToken is the domain representation of a row in password_reset_tokens.
type ResetToken struct {
	ID        string
	UserID    string
	TokenHash []byte
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}

// NewResetToken holds the fields needed to store a password reset token.
type NewResetToken struct {
	UserID    string
	TokenHash []byte
	ExpiresAt time.Time
}

// UserRepository persists users.
type UserRepository interface {
	// Create inserts a user. Errors: ErrEmailTaken, ErrUsernameTaken.
	Create(ctx context.Context, u NewUser) (User, error)
	// GetByID, GetByEmail and GetByUsername return ErrNotFound when absent.
	// Email and username lookups are case-insensitive.
	GetByID(ctx context.Context, id string) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
	GetByUsername(ctx context.Context, username string) (User, error)
	// Update replaces the profile fields. Errors: ErrNotFound, ErrUsernameTaken.
	Update(ctx context.Context, id string, u UpdateUser) (User, error)
	// UpdatePassword, UpdateLastLogin and Deactivate return ErrNotFound when
	// no user has the id.
	UpdatePassword(ctx context.Context, id, hash string) error
	UpdateLastLogin(ctx context.Context, id string, at time.Time) error
	Deactivate(ctx context.Context, id string) error
}

// TokenRepository persists refresh and password reset tokens.
//
// Deviation from the design sketch: the generated queries compare against the
// database clock (now()), so the `before`/`at` time parameters of
// DeleteExpired*, MarkPasswordResetTokenUsed and
// InvalidateUserPasswordResetTokens are dropped.
type TokenRepository interface {
	CreateRefreshToken(ctx context.Context, t NewRefreshToken) (RefreshToken, error)
	// GetRefreshTokenByHash returns ErrNotFound when absent. It locks the row
	// (FOR UPDATE), so call it inside WithTx before rotating.
	GetRefreshTokenByHash(ctx context.Context, hash []byte) (RefreshToken, error)
	// RotateRefreshToken revokes oldID and points it at newID. It returns
	// ErrAlreadyRevoked when oldID is missing or already revoked.
	RotateRefreshToken(ctx context.Context, oldID, newID string) error
	// RevokeRefreshTokenFamily and RevokeAllUserRefreshTokens revoke every
	// active matching token. Matching nothing is not an error.
	RevokeRefreshTokenFamily(ctx context.Context, familyID string) error
	RevokeAllUserRefreshTokens(ctx context.Context, userID string) error
	// DeleteExpiredRefreshTokens deletes tokens expired per the database clock
	// and returns the number removed.
	DeleteExpiredRefreshTokens(ctx context.Context) (int64, error)

	CreatePasswordResetToken(ctx context.Context, t NewResetToken) error
	// GetPasswordResetTokenByHash returns ErrNotFound when absent.
	GetPasswordResetTokenByHash(ctx context.Context, hash []byte) (ResetToken, error)
	// MarkPasswordResetTokenUsed reports whether this call consumed the token.
	// It is false when the token is already used, expired or missing.
	MarkPasswordResetTokenUsed(ctx context.Context, id string) (bool, error)
	// InvalidateUserPasswordResetTokens marks all unused tokens of the user used.
	InvalidateUserPasswordResetTokens(ctx context.Context, userID string) error
	// DeleteExpiredPasswordResetTokens returns the number removed.
	DeleteExpiredPasswordResetTokens(ctx context.Context) (int64, error)
}

// Repository combines both repositories with transaction support.
type Repository interface {
	UserRepository
	TokenRepository
	// WithTx runs fn in a transaction: it commits when fn returns nil and
	// rolls back otherwise. The Repository passed to fn is bound to the
	// transaction. Calling WithTx on it joins the same transaction.
	WithTx(ctx context.Context, fn func(Repository) error) error
}
