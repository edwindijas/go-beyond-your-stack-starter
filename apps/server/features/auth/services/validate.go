package services

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	maxNameLen     = 100
	maxEmailLen    = 255
	minUsernameLen = 3
	maxUsernameLen = 100
	minPasswordLen = 8
	maxPasswordLen = 72 // bcrypt input limit, in bytes
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// fieldErrors collects validation failures.
type fieldErrors struct{ list []FieldError }

func (f *fieldErrors) add(field, msg string) {
	f.list = append(f.list, FieldError{Field: field, Message: msg})
}

// err returns nil when nothing failed, otherwise a *ValidationError.
func (f *fieldErrors) err() error {
	if len(f.list) == 0 {
		return nil
	}
	return &ValidationError{Fields: f.list}
}

// normalizeEmail trims and lower-cases an email.
func normalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// checkName validates a trimmed name of 1..100 characters.
func (f *fieldErrors) checkName(field, v string) {
	if n := utf8.RuneCountInString(v); n < 1 || n > maxNameLen {
		f.add(field, "must be 1 to 100 characters")
	}
}

// checkEmail validates a normalised email: <=255 characters, plain address.
func (f *fieldErrors) checkEmail(field, v string) {
	if v == "" || len(v) > maxEmailLen {
		f.add(field, "must be a valid email of at most 255 characters")
		return
	}
	addr, err := mail.ParseAddress(v)
	if err != nil || addr.Address != v || addr.Name != "" {
		f.add(field, "must be a valid email of at most 255 characters")
	}
}

// checkUsername validates a trimmed, non-empty username.
func (f *fieldErrors) checkUsername(field, v string) {
	if n := utf8.RuneCountInString(v); n < minUsernameLen || n > maxUsernameLen || !usernamePattern.MatchString(v) {
		f.add(field, "must be 3 to 100 letters, digits, '_', '.' or '-'")
	}
}

// checkPassword validates length: at least 8 characters, at most 72 bytes.
func (f *fieldErrors) checkPassword(field, v string) {
	if utf8.RuneCountInString(v) < minPasswordLen || len(v) > maxPasswordLen {
		f.add(field, "must be 8 characters to 72 bytes")
	}
}

// validatePassword is the standalone password check (used by reset).
func validatePassword(field, v string) error {
	var f fieldErrors
	f.checkPassword(field, v)
	return f.err()
}
