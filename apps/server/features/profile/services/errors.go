package services

import (
	"errors"
	"strings"
)

// Sentinel errors returned by Service. Match them with errors.Is.
var (
	// ErrUnauthorized means the context carries no user id.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrInvalidInput wraps field-level validation failures (see *ValidationError).
	// Controllers answer 422.
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotFound means the user does not exist or is inactive.
	ErrNotFound = errors.New("user not found")
	// ErrUsernameTaken means another user has the username, ignoring case.
	// Controllers answer 409.
	ErrUsernameTaken = errors.New("username already taken")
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
