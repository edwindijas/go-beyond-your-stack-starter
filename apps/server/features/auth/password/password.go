// Package password hashes and verifies passwords with bcrypt.
package password

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// MaxBytes is the longest password bcrypt accepts.
const MaxBytes = 72

// DefaultCost is the production bcrypt cost.
const DefaultCost = 12

// ErrTooLong is returned when a password exceeds MaxBytes bytes.
var ErrTooLong = errors.New("password: longer than 72 bytes")

// Hasher hashes and verifies passwords at a fixed bcrypt cost.
type Hasher struct {
	cost int
}

// NewHasher returns a Hasher with the given cost. A cost outside the range
// bcrypt supports (4..31) falls back to DefaultCost. Tests may pass
// bcrypt.MinCost for speed.
func NewHasher(cost int) Hasher {
	if cost < bcrypt.MinCost || cost > bcrypt.MaxCost {
		cost = DefaultCost
	}
	return Hasher{cost: cost}
}

// Cost returns the configured bcrypt cost.
func (h Hasher) Cost() int { return h.cost }

// Hash returns the bcrypt hash of plain, or ErrTooLong if plain is longer than
// 72 bytes.
func (h Hasher) Hash(plain string) (string, error) {
	if len(plain) > MaxBytes {
		return "", ErrTooLong
	}
	cost := h.cost
	if cost == 0 {
		cost = DefaultCost
	}
	b, err := bcrypt.GenerateFromPassword([]byte(plain), cost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(b), nil
}

// Verify reports whether plain matches hash. The comparison is constant-time
// (bcrypt). Malformed hashes and over-long input return false.
func (h Hasher) Verify(hash, plain string) bool {
	if len(plain) > MaxBytes {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
