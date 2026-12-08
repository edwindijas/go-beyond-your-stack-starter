package services

import (
	"errors"
	"strings"
)

// Sentinel errors returned by AuthService. Controllers map them to statuses.
var (
	// ErrInvalidInput wraps field-level validation failures (see *ValidationError).
	ErrInvalidInput = errors.New("invalid input")
	// ErrEmailTaken means the email is already registered.
	ErrEmailTaken = errors.New("email already registered")
	// ErrUsernameTaken means the username is already in use.
	ErrUsernameTaken = errors.New("username already taken")
	// ErrInvalidCredentials covers unknown email, wrong password and inactive accounts.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrIncorrectPassword means the current password given to ChangePassword is wrong.
	ErrIncorrectPassword = errors.New("current password is incorrect")
	// ErrInvalidToken means a refresh token is unknown, expired, revoked or reused.
	ErrInvalidToken = errors.New("invalid token")
	// ErrInvalidResetToken means a reset token is unknown, expired or used.
	ErrInvalidResetToken = errors.New("invalid reset token")
	// ErrUnauthorized means the caller is not authenticated or no longer active.
	ErrUnauthorized = errors.New("unauthorized")
)

// FieldError describes one invalid field. Message never contains the value.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError lists every invalid field. It matches ErrInvalidInput with
// errors.Is and can be extracted with errors.As.
type ValidationError struct {
	Fields []FieldError
}

// Error implements error. The text lists field names and rules, never values.
func (e *ValidationError) Error() string {
	parts := make([]string, 0, len(e.Fields))
	for _, f := range e.Fields {
		parts = append(parts, f.Field+": "+f.Message)
	}
	return ErrInvalidInput.Error() + ": " + strings.Join(parts, "; ")
}

// Unwrap lets errors.Is(err, ErrInvalidInput) succeed.
func (e *ValidationError) Unwrap() error { return ErrInvalidInput }
